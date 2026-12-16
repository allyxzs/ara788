package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7880

func uso() {
	fmt.Print(`ARA 788 — GraphQL Studio (teia de aranha)
Schema, queries e performance validados localmente. Nada sai da máquina.

Uso:
  ara788 demo                    análise determinística de exemplo
  ara788 analisar [arquivo.json] {"schema":"...","query":"..."} (sem arquivo: stdin)
  ara788 analisar --json arq     relatório em JSON
  ara788 grafico [arquivo]       gera assets/grafico.svg (ou stdout)
  ara788 serve                   teia interativa em http://127.0.0.1:7880
  ara788 --version | --help
`)
}

type pedido struct {
	Schema string `json:"schema"`
	Query  string `json:"query"`
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara788", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "analisar":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler entrada:", err)
			os.Exit(1)
		}
		var p pedido
		if err := json.Unmarshal(dados, &p); err != nil || p.Query == "" {
			fmt.Fprintln(os.Stderr, `JSON inválido: esperado {"schema":"type Query {...}","query":"{ ... }"}`)
			os.Exit(1)
		}
		if p.Schema == "" {
			p.Schema = SchemaDemo
		}
		rel := Analisar(p.Schema, p.Query)
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if !rel.Valida {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
