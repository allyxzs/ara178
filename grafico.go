package main

import (
	"fmt"
	"strings"
)

// grafico.svg gerado pelo próprio código: nota por cômodo da demo,
// determinístico byte a byte (make check faz diff).

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func graficoSVG() string {
	av := demoAvaliacao()
	const (
		largura  = 880
		margem   = 210
		barraMax = 520
		linhaH   = 52
		topo     = 96
	)
	altura := topo + len(av.Comodos)*linhaH + 70
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#171512"/>` + "\n")
	b.WriteString(`<text x="36" y="46" font-family="sans-serif" font-size="26" font-weight="bold" fill="#f5ead6">ARA 178 · Casa &amp; Manutenção</text>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="72" font-family="sans-serif" font-size="15" fill="#b8a888">Nota por cômodo da casa de demonstração (referência %s) · nota da casa %d/100</text>`+"\n", av.Referencia, av.NotaCasa)
	for i, c := range av.Comodos {
		y := topo + i*linhaH
		w := barraMax * c.Nota / 100
		cor := "#ffb020"
		if c.Nota < 50 {
			cor = "#ff5a3c"
		} else if c.Nota >= 80 {
			cor = "#ffd166"
		}
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="16" fill="#f5ead6">%s</text>`+"\n", y+24, escaparXML(c.Nome))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="26" rx="13" fill="#2a251c"/>`+"\n", margem, y, barraMax)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="26" rx="13" fill="%s"/>`+"\n", margem, y, w, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="16" font-weight="bold" fill="#ffb020">%d</text>`+"\n", margem+barraMax+18, y+20, c.Nota)
	}
	fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="13" fill="#8a7c5f">Eletricidade, gás e estrutura: sempre profissional. Gerado pelo comando grafico do ara178.</text>`+"\n", altura-24)
	b.WriteString("</svg>\n")
	return b.String()
}
