package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "não encontrado", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara788", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"schema": SchemaDemo, "query": QueryDemo, "relatorio": RelatorioDemo()})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var p pedido
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&p); err != nil || p.Query == "" {
			http.Error(w, `JSON inválido: {"schema":"...","query":"..."}`, http.StatusBadRequest)
			return
		}
		if p.Schema == "" {
			p.Schema = SchemaDemo
		}
		jsonOut(w, Analisar(p.Schema, p.Query))
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 788 GraphQL Studio em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
