package main

import (
	"fmt"
	"strings"
)

// EntradaDemo é fictícia e fixa: a demo é determinística e offline.
func EntradaDemo() Entrada {
	return Entrada{
		Canal:        "whatsapp",
		Objetivo:     "pedido",
		Destinatario: "Marina",
		Texto:        "você nunca manda aquele negócio, quero agora qualquer hora",
	}
}

func Formatar(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 201 · Mensagens Claras — canal %s (limite ideal %d caracteres)\n", r.Canal, r.LimiteCanal)
	fmt.Fprintf(&b, "Clareza %d/100 · Gentileza %d/100 · Direção %d/100 → %s\n", r.Clareza, r.Gentileza, r.Direcao, r.Veredito)
	fmt.Fprintf(&b, "Palavras: %d · Frases: %d · Segredos mascarados: %d\n", r.Palavras, r.Frases, r.Mascarados)
	b.WriteString("Achados:\n")
	for _, a := range r.Achados {
		fmt.Fprintf(&b, "  - %s\n", a)
	}
	b.WriteString("Sugestões:\n")
	for _, s := range r.Sugestoes {
		fmt.Fprintf(&b, "  - %s\n", s)
	}
	fmt.Fprintf(&b, "Versão revisada: %s\n", r.Revisada)
	return b.String()
}

func DemoTexto() string {
	return "Demo determinística (dados fictícios, referência fixa 2026-12-16)\n" +
		"Mensagem original: " + EntradaDemo().Texto + "\n\n" +
		Formatar(Analisar(EntradaDemo()))
}
