package main

import (
	"strings"
	"testing"
)

func temRegra(r Relatorio, regra string) bool {
	for _, a := range r.Achados {
		if a.Regra == regra {
			return true
		}
	}
	return false
}

func TestDemoValidaComN1(t *testing.T) {
	r := RelatorioDemo()
	if !r.Valida {
		t.Fatalf("demo deveria ser válida: %+v", r.Achados)
	}
	if !temRegra(r, "n-mais-1") {
		t.Errorf("demo deveria alertar N+1 em pedidos.cliente/itens: %+v", r.Achados)
	}
	// pedidos: 1 + 10*(id,total,status) + cliente(10 + 100+100) + itens(10+100+100) = 1+30+210+210=451? confere via custo>100
	if r.Custo <= limiteCusto {
		t.Errorf("custo da demo = %d, esperado acima do limite", r.Custo)
	}
	if r.Profundidade != 3 {
		t.Errorf("profundidade = %d, esperado 3", r.Profundidade)
	}
}

func TestCampoDesconhecido(t *testing.T) {
	r := Analisar(SchemaDemo, `{ pedidos { id cor } }`)
	if r.Valida || !temRegra(r, "campo-desconhecido") {
		t.Fatalf("esperava campo-desconhecido: %+v", r)
	}
}

func TestEscalarComFilhosEObjetoSemSub(t *testing.T) {
	r := Analisar(SchemaDemo, `{ pedido(id:"1") { total { x } cliente } }`)
	if !temRegra(r, "escalar-com-filhos") || !temRegra(r, "objeto-sem-subselecao") {
		t.Fatalf("achados: %+v", r.Achados)
	}
}

func TestArgumentoDesconhecido(t *testing.T) {
	r := Analisar(SchemaDemo, `{ pedidos(limite: 5) { id } }`)
	if !temRegra(r, "argumento-desconhecido") || !temRegra(r, "lista-sem-limite") {
		t.Fatalf("achados: %+v", r.Achados)
	}
}

func TestAliasEVariaveis(t *testing.T) {
	r := Analisar(SchemaDemo, `query Q($id: ID!) { destaque: pedido(id: $id) { id total } }`)
	if !r.Valida || r.Campos != 3 {
		t.Fatalf("alias/variáveis: %+v", r)
	}
}

func TestQueryLeveSemAchados(t *testing.T) {
	r := Analisar(SchemaDemo, `{ pedido(id:"1") { id total status } }`)
	if !r.Valida || len(r.Achados) != 0 || r.Custo != 4 {
		t.Fatalf("query leve: %+v", r)
	}
}

func TestSintaxeQuebrada(t *testing.T) {
	r := Analisar(SchemaDemo, `{ pedidos { id }`)
	if r.Valida || !temRegra(r, "sintaxe") {
		t.Fatalf("sintaxe: %+v", r)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "pedidos") {
		t.Fatal("grafico não determinístico")
	}
}
