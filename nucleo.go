package main

// Núcleo GraphQL: parser de schema SDL simples + parser de query,
// validação de campos/argumentos, custo/complexidade, profundidade e
// detecção de risco N+1 (lista de objetos com sub-objeto = 1 query por item).

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type CampoSchema struct {
	Nome string
	Tipo string // ex.: [Pedido!]!
	Args map[string]string
}

type TipoSchema struct {
	Nome   string
	Campos map[string]CampoSchema
	Ordem  []string
}

type Schema struct {
	Tipos map[string]*TipoSchema
	Raiz  string // Query
}

var escalares = map[string]bool{"String": true, "Int": true, "Float": true, "Boolean": true, "ID": true}

func tipoBase(t string) string {
	return strings.Trim(t, "[]!")
}
func ehLista(t string) bool { return strings.HasPrefix(strings.TrimSpace(t), "[") }

var reTipo = regexp.MustCompile(`(?s)type\s+(\w+)\s*(?:implements[^{]*)?\{(.*?)\n\}`)
var reCampo = regexp.MustCompile(`(?m)^\s*(\w+)\s*(?:\(([^)]*)\))?\s*:\s*([\[\]\w!]+)`)

func ParseSchema(sdl string) *Schema {
	s := &Schema{Tipos: map[string]*TipoSchema{}, Raiz: "Query"}
	for _, m := range reTipo.FindAllStringSubmatch(sdl, -1) {
		t := &TipoSchema{Nome: m[1], Campos: map[string]CampoSchema{}}
		for _, cm := range reCampo.FindAllStringSubmatch(m[2], -1) {
			c := CampoSchema{Nome: cm[1], Tipo: cm[3], Args: map[string]string{}}
			for _, arg := range strings.Split(cm[2], ",") {
				partes := strings.SplitN(strings.TrimSpace(arg), ":", 2)
				if len(partes) == 2 {
					c.Args[strings.TrimSpace(partes[0])] = strings.TrimSpace(partes[1])
				}
			}
			t.Campos[c.Nome] = c
			t.Ordem = append(t.Ordem, c.Nome)
		}
		s.Tipos[t.Nome] = t
	}
	return s
}

// --- query ---
type Selecao struct {
	Nome     string // campo (sem alias)
	Alias    string
	Args     []string
	Filhos   []*Selecao
	Fragment bool
}

type token struct{ tipo, valor string }

func tokenizar(q string) []token {
	var toks []token
	i := 0
	for i < len(q) {
		c := q[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',':
			i++
		case c == '#':
			for i < len(q) && q[i] != '\n' {
				i++
			}
		case strings.ContainsRune("{}():@$![]=", rune(c)):
			if strings.HasPrefix(q[i:], "...") {
				toks = append(toks, token{"...", "..."})
				i += 3
			} else {
				toks = append(toks, token{string(c), string(c)})
				i++
			}
		case c == '"':
			j := i + 1
			for j < len(q) && q[j] != '"' {
				if q[j] == '\\' {
					j++
				}
				j++
			}
			toks = append(toks, token{"string", q[i:min(j+1, len(q))]})
			i = j + 1
		case c == '.' && strings.HasPrefix(q[i:], "..."):
			toks = append(toks, token{"...", "..."})
			i += 3
		default:
			j := i
			for j < len(q) && (isAlnum(q[j]) || q[j] == '_' || q[j] == '-' || q[j] == '.') {
				j++
			}
			if j == i {
				i++
			} else {
				toks = append(toks, token{"nome", q[i:j]})
				i = j
			}
		}
	}
	return toks
}

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) peek() token {
	if p.pos < len(p.toks) {
		return p.toks[p.pos]
	}
	return token{"fim", ""}
}
func (p *parser) next() token { t := p.peek(); p.pos++; return t }

// ParseQuery aceita `{ ... }` ou `query Nome($v: Tipo) { ... }`.
func ParseQuery(q string) ([]*Selecao, error) {
	p := &parser{toks: tokenizar(q)}
	if p.peek().valor == "query" || p.peek().valor == "mutation" {
		p.next()
		if p.peek().tipo == "nome" {
			p.next()
		}
		if p.peek().tipo == "(" { // variáveis
			depth := 0
			for {
				t := p.next()
				if t.tipo == "(" {
					depth++
				}
				if t.tipo == ")" {
					depth--
					if depth == 0 {
						break
					}
				}
				if t.tipo == "fim" {
					return nil, fmt.Errorf("parênteses de variáveis não fechados")
				}
			}
		}
	}
	if p.next().tipo != "{" {
		return nil, fmt.Errorf("query deve começar com { ou query Nome {")
	}
	sels, err := p.selecoes()
	if err != nil {
		return nil, err
	}
	if p.next().tipo != "}" {
		return nil, fmt.Errorf("faltou fechar } da query")
	}
	return sels, nil
}

func (p *parser) selecoes() ([]*Selecao, error) {
	var out []*Selecao
	for p.peek().tipo != "}" && p.peek().tipo != "fim" {
		if p.peek().tipo == "..." {
			p.next()
			nome := p.next() // fragmento ou "on"
			if nome.valor == "on" {
				p.next() // tipo
				if p.next().tipo != "{" {
					return nil, fmt.Errorf("fragmento inline sem {")
				}
				filhos, err := p.selecoes()
				if err != nil {
					return nil, err
				}
				p.next() // }
				out = append(out, filhos...)
			} else {
				out = append(out, &Selecao{Nome: nome.valor, Fragment: true})
			}
			continue
		}
		nome := p.next()
		if nome.tipo != "nome" {
			return nil, fmt.Errorf("esperava nome de campo, veio %q", nome.valor)
		}
		sel := &Selecao{Nome: nome.valor}
		if p.peek().tipo == ":" { // alias: campo
			p.next()
			campo := p.next()
			sel.Alias, sel.Nome = nome.valor, campo.valor
		}
		if p.peek().tipo == "(" {
			p.next()
			depth := 1
			for depth > 0 {
				t := p.next()
				if t.tipo == "fim" {
					return nil, fmt.Errorf("argumentos não fechados em %s", sel.Nome)
				}
				if t.tipo == "(" || t.tipo == "{" || t.tipo == "[" {
					depth++
				}
				if t.tipo == ")" || t.tipo == "}" || t.tipo == "]" {
					depth--
				}
				if depth == 1 && t.tipo == "nome" && p.peek().tipo == ":" {
					sel.Args = append(sel.Args, t.valor)
				}
			}
		}
		for p.peek().tipo == "@" { // diretivas @include(if: ...)
			p.next()
			p.next()
			if p.peek().tipo == "(" {
				depth := 0
				for {
					t := p.next()
					if t.tipo == "(" {
						depth++
					}
					if t.tipo == ")" {
						depth--
						if depth == 0 {
							break
						}
					}
					if t.tipo == "fim" {
						break
					}
				}
			}
		}
		if p.peek().tipo == "{" {
			p.next()
			filhos, err := p.selecoes()
			if err != nil {
				return nil, err
			}
			if p.next().tipo != "}" {
				return nil, fmt.Errorf("faltou } em %s", sel.Nome)
			}
			sel.Filhos = filhos
		}
		out = append(out, sel)
	}
	return out, nil
}

// --- análise ---
type Achado struct {
	Severidade string `json:"severidade"` // erro | alerta | info
	Regra      string `json:"regra"`
	Caminho    string `json:"caminho"`
	Mensagem   string `json:"mensagem"`
}

type Relatorio struct {
	Valida       bool           `json:"valida"`
	Custo        int            `json:"custo"`
	Profundidade int            `json:"profundidade"`
	Campos       int            `json:"campos"`
	CustoPorRaiz map[string]int `json:"custo_por_raiz"`
	Achados      []Achado       `json:"achados"`
	Veredito     string         `json:"veredito"`
}

const (
	limiteCusto        = 100
	limiteProfundidade = 6
	multiplicadorLista = 10
)

func Analisar(schemaSDL, query string) Relatorio {
	schema := ParseSchema(schemaSDL)
	rel := Relatorio{CustoPorRaiz: map[string]int{}, Achados: []Achado{}}
	sels, err := ParseQuery(query)
	if err != nil {
		rel.Achados = append(rel.Achados, Achado{"erro", "sintaxe", "", err.Error()})
		rel.Veredito = "query não parseou — corrija a sintaxe"
		return rel
	}
	raiz := schema.Tipos[schema.Raiz]
	if raiz == nil {
		rel.Achados = append(rel.Achados, Achado{"erro", "schema-sem-query", "", "schema sem type Query"})
		rel.Veredito = "schema inválido"
		return rel
	}
	for _, sel := range sels {
		rel.CustoPorRaiz[sel.Nome] = rel.visitar(schema, raiz, sel, sel.Nome, 1, 1)
		rel.Custo += rel.CustoPorRaiz[sel.Nome]
	}
	erros := 0
	for _, a := range rel.Achados {
		if a.Severidade == "erro" {
			erros++
		}
	}
	if rel.Custo > limiteCusto {
		rel.Achados = append(rel.Achados, Achado{"alerta", "custo-alto", "",
			fmt.Sprintf("custo %d acima do limite %d — pagine listas ou corte campos", rel.Custo, limiteCusto)})
	}
	if rel.Profundidade > limiteProfundidade {
		rel.Achados = append(rel.Achados, Achado{"alerta", "profundidade", "",
			fmt.Sprintf("profundidade %d acima de %d — risco de query explosiva", rel.Profundidade, limiteProfundidade)})
	}
	rel.Valida = erros == 0
	switch {
	case !rel.Valida:
		rel.Veredito = fmt.Sprintf("inválida: %d erro(s) contra o schema", erros)
	case len(rel.Achados) > 0:
		rel.Veredito = fmt.Sprintf("válida, mas com %d alerta(s) de performance", len(rel.Achados))
	default:
		rel.Veredito = "válida e leve — a aranha aprova a teia"
	}
	return rel
}

func (r *Relatorio) visitar(s *Schema, pai *TipoSchema, sel *Selecao, caminho string, prof, mult int) int {
	if prof > r.Profundidade {
		r.Profundidade = prof
	}
	if sel.Fragment {
		r.Achados = append(r.Achados, Achado{"info", "fragmento", caminho,
			"fragmento nomeado não expandido nesta análise (defina-o inline para validar)"})
		return 1
	}
	r.Campos++
	campo, ok := pai.Campos[sel.Nome]
	if !ok {
		disponiveis := append([]string{}, pai.Ordem...)
		sort.Strings(disponiveis)
		r.Achados = append(r.Achados, Achado{"erro", "campo-desconhecido", caminho,
			fmt.Sprintf("%s não tem campo %q (tem: %s)", pai.Nome, sel.Nome, strings.Join(disponiveis, ", "))})
		return mult
	}
	for _, arg := range sel.Args {
		if _, ok := campo.Args[arg]; !ok {
			r.Achados = append(r.Achados, Achado{"erro", "argumento-desconhecido", caminho,
				fmt.Sprintf("%s.%s não aceita argumento %q", pai.Nome, sel.Nome, arg)})
		}
	}
	base := tipoBase(campo.Tipo)
	custo := mult
	if escalares[base] || s.Tipos[base] == nil {
		if len(sel.Filhos) > 0 {
			r.Achados = append(r.Achados, Achado{"erro", "escalar-com-filhos", caminho,
				fmt.Sprintf("%s é %s (escalar) e não aceita subseleção", sel.Nome, campo.Tipo)})
		}
		return custo
	}
	if len(sel.Filhos) == 0 {
		r.Achados = append(r.Achados, Achado{"erro", "objeto-sem-subselecao", caminho,
			fmt.Sprintf("%s retorna %s — precisa de subseleção { ... }", sel.Nome, campo.Tipo)})
		return custo
	}
	multFilho := mult
	if ehLista(campo.Tipo) {
		multFilho = mult * multiplicadorLista
		// N+1: lista de objetos pedindo sub-objeto => resolver por item
		for _, f := range sel.Filhos {
			if fc, ok := s.Tipos[base].Campos[f.Nome]; ok && s.Tipos[tipoBase(fc.Tipo)] != nil {
				r.Achados = append(r.Achados, Achado{"alerta", "n-mais-1", caminho + "." + f.Nome,
					fmt.Sprintf("%s é lista e %s é objeto: sem DataLoader vira 1 + N consultas", sel.Nome, f.Nome)})
			}
		}
		if _, temLimite := campo.Args["first"]; temLimite {
			usou := false
			for _, a := range sel.Args {
				if a == "first" || a == "limit" {
					usou = true
				}
			}
			if !usou {
				r.Achados = append(r.Achados, Achado{"alerta", "lista-sem-limite", caminho,
					fmt.Sprintf("%s é lista paginável — passe first: N para não trazer tudo", sel.Nome)})
			}
		}
	}
	for _, f := range sel.Filhos {
		custo += r.visitar(s, s.Tipos[base], f, caminho+"."+f.Nome, prof+1, multFilho)
	}
	return custo
}

func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "válida: %v · custo: %d (limite %d) · profundidade: %d · campos: %d\nveredito: %s\n",
		r.Valida, r.Custo, limiteCusto, r.Profundidade, r.Campos, r.Veredito)
	if len(r.Achados) == 0 {
		b.WriteString("nenhum achado — teia limpa\n")
	}
	for _, a := range r.Achados {
		fmt.Fprintf(&b, "[%s] %s %s — %s\n", a.Severidade, a.Regra, a.Caminho, a.Mensagem)
	}
	return b.String()
}
