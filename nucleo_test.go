package main

import (
	"strings"
	"testing"
)

func TestMensagemBoaPontuaAlto(t *testing.T) {
	r := Analisar(Entrada{Canal: "whatsapp", Objetivo: "pedido", Destinatario: "Marina",
		Texto: "Oi, Marina! Você consegue enviar o relatório até amanhã às 10h, por favor? Obrigado!"})
	if r.Clareza < 80 || r.Gentileza < 80 || r.Direcao < 80 {
		t.Fatalf("mensagem boa deveria pontuar alto: %+v", r)
	}
}

func TestMensagemDuraEVagaPontuaBaixo(t *testing.T) {
	r := Analisar(EntradaDemo())
	if r.Gentileza >= 60 || r.Direcao >= 70 {
		t.Fatalf("demo dura/vaga deveria pontuar baixo: %+v", r)
	}
	if !strings.Contains(r.Revisada, "Oi, Marina!") || !strings.Contains(r.Revisada, "Obrigado!") {
		t.Fatalf("revisada sem saudação/agradecimento: %q", r.Revisada)
	}
	if strings.Contains(strings.ToLower(r.Revisada), "você nunca") {
		t.Fatalf("revisada manteve absoluto duro: %q", r.Revisada)
	}
}

func TestMascaramentoDeSegredo(t *testing.T) {
	r := Analisar(Entrada{Canal: "slack", Objetivo: "aviso",
		Texto: "segue a senha: abc123secreta e o token sk-1234567890abcdef para testar"})
	if r.Mascarados != 2 {
		t.Fatalf("esperava 2 mascarados, veio %d", r.Mascarados)
	}
	if strings.Contains(r.Revisada, "abc123secreta") || strings.Contains(r.Revisada, "sk-1234") {
		t.Fatalf("segredo vazou na revisada: %q", r.Revisada)
	}
}

func TestLimiteDoCanal(t *testing.T) {
	longa := strings.Repeat("palavra ", 40)
	sms := Analisar(Entrada{Canal: "sms", Objetivo: "aviso", Texto: longa})
	email := Analisar(Entrada{Canal: "email", Objetivo: "aviso", Texto: longa})
	if sms.Clareza >= email.Clareza {
		t.Fatalf("SMS longo deveria perder clareza: sms=%d email=%d", sms.Clareza, email.Clareza)
	}
	if sms.LimiteCanal != 160 {
		t.Fatalf("limite SMS errado: %d", sms.LimiteCanal)
	}
}

func TestCaixaAltaPenaliza(t *testing.T) {
	r := Analisar(Entrada{Canal: "whatsapp", Objetivo: "pedido", Texto: "MANDA O RELATORIO AGORA POR FAVOR"})
	normal := Analisar(Entrada{Canal: "whatsapp", Objetivo: "pedido", Texto: "Manda o relatorio agora por favor"})
	if r.Gentileza >= normal.Gentileza {
		t.Fatalf("caixa alta deveria penalizar gentileza: %d vs %d", r.Gentileza, normal.Gentileza)
	}
}

func TestVazia(t *testing.T) {
	r := Analisar(Entrada{})
	if r.Clareza != 0 || r.Revisada != "" {
		t.Fatalf("vazia deveria zerar: %+v", r)
	}
}

func TestDemoDeterministica(t *testing.T) {
	if DemoTexto() != DemoTexto() {
		t.Fatal("demo não é determinística")
	}
	if !strings.Contains(DemoTexto(), "ARA 201") {
		t.Fatal("demo sem cabeçalho")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.HasPrefix(g, "<svg") || !strings.Contains(g, "Clareza") {
		t.Fatal("gráfico inválido ou não determinístico")
	}
}
