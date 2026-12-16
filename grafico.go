package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG determinístico: custo por campo raiz da demo, fios da teia.
func GraficoSVG() string {
	rel := RelatorioDemo()
	nomes := make([]string, 0, len(rel.CustoPorRaiz))
	max := 1
	for n, c := range rel.CustoPorRaiz {
		nomes = append(nomes, n)
		if c > max {
			max = c
		}
	}
	sort.Strings(nomes)
	var b strings.Builder
	altura := 110 + len(nomes)*52
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"%d\" viewBox=\"0 0 820 %d\">\n", altura, altura)
	fmt.Fprintf(&b, "<rect width=\"820\" height=\"%d\" fill=\"#191423\"/>\n", altura)
	b.WriteString("<text x=\"24\" y=\"40\" font-family=\"Georgia,serif\" font-size=\"26\" fill=\"#f3ead8\">ARA 788 · GraphQL Studio — custo por campo raiz (demo)</text>\n")
	fmt.Fprintf(&b, "<text x=\"24\" y=\"64\" font-family=\"monospace\" font-size=\"13\" fill=\"#b8a8d0\">custo total %d · profundidade %d · lista multiplica filhos por %d</text>\n", rel.Custo, rel.Profundidade, multiplicadorLista)
	for i, n := range nomes {
		y := 88 + i*52
		w := rel.CustoPorRaiz[n] * 430 / max
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" font-family=\"monospace\" font-size=\"15\" fill=\"#f3ead8\">%s</text>\n", y+20, n)
		fmt.Fprintf(&b, "<line x1=\"210\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#8f7fc0\" stroke-width=\"2\" stroke-dasharray=\"5 4\"/>\n", y+14, 210+w, y+14)
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"%d\" r=\"11\" fill=\"#e8b33d\" stroke=\"#f3ead8\" stroke-width=\"3\"/>\n", 210+w, y+14)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"monospace\" font-size=\"15\" fill=\"#f3ead8\">%d</text>\n", 230+w, y+20, rel.CustoPorRaiz[n])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
