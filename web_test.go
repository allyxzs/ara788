package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRotas(t *testing.T) {
	h := rotas()
	casos := []struct {
		metodo, caminho, corpo string
		status                 int
		contem                 string
	}{
		{"GET", "/api/health", "", 200, `"porta": 7880`},
		{"GET", "/api/demo", "", 200, "relatorio"},
		{"GET", "/", "", 200, "teia"},
		{"POST", "/api/analisar", `{"query":"{ pedido(id:\"1\") { id } }"}`, 200, `"valida": true`},
		{"POST", "/api/analisar", `{}`, 400, ""},
		{"GET", "/api/analisar", "", 405, ""},
		{"GET", "/nada", "", 404, ""},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c.metodo, c.caminho, strings.NewReader(c.corpo))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("%s %s = %d, esperado %d", c.metodo, c.caminho, rec.Code, c.status)
		}
		if c.contem != "" && !strings.Contains(rec.Body.String(), c.contem) {
			t.Errorf("%s %s sem %q", c.metodo, c.caminho, c.contem)
		}
	}
	var _ = http.MethodGet
}
