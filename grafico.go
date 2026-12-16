package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha os três medidores da demo. Determinístico byte a byte.
func GraficoSVG() string {
	r := Analisar(EntradaDemo())
	barras := []struct {
		rotulo string
		valor  int
		cor    string
	}{
		{"Clareza", r.Clareza, "#b6f09c"},
		{"Gentileza", r.Gentileza, "#d4ff4f"},
		{"Direção", r.Direcao, "#7ee787"},
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="720" height="360" viewBox="0 0 720 360">` + "\n")
	b.WriteString(`<rect width="720" height="360" rx="24" fill="#050807"/>` + "\n")
	b.WriteString(`<text x="36" y="52" font-family="sans-serif" font-size="24" font-weight="700" fill="#f2ffe8">ARA 201 · Mensagens Claras</text>` + "\n")
	b.WriteString(`<text x="36" y="80" font-family="sans-serif" font-size="14" fill="#9db8a4">Medidores da mensagem de demonstração (WhatsApp)</text>` + "\n")
	for i, barra := range barras {
		y := 120 + i*68
		largura := barra.valor * 520 / 100
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="15" fill="#e8f5e9">%s</text>`+"\n", y+4, barra.rotulo)
		fmt.Fprintf(&b, `<rect x="150" y="%d" width="520" height="22" rx="11" fill="#14201a"/>`+"\n", y-14)
		fmt.Fprintf(&b, `<rect x="150" y="%d" width="%d" height="22" rx="11" fill="%s"/>`+"\n", y-14, largura, barra.cor)
		fmt.Fprintf(&b, `<text x="680" y="%d" font-family="sans-serif" font-size="16" font-weight="700" fill="%s" text-anchor="end">%d</text>`+"\n", y+4, barra.cor, barra.valor)
	}
	fmt.Fprintf(&b, `<text x="36" y="336" font-family="sans-serif" font-size="13" fill="#9db8a4">Veredito: %s · gerado pelo próprio ara201 (comando grafico)</text>`+"\n", r.Veredito)
	b.WriteString("</svg>\n")
	return b.String()
}
