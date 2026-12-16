package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"
const porta = 2010

func uso() {
	fmt.Println(`ARA 201 · Mensagens Claras — mensagens diretas e gentis em qualquer canal

Uso:
  ara201 demo                      demonstração determinística offline
  ara201 analisar <arquivo.json>   analisa {"canal","objetivo","destinatario","texto"}
  ara201 grafico [saida.svg]       gera o gráfico SVG dos medidores da demo
  ara201 serve                     página local em http://127.0.0.1:2010
  ara201 --version                 versão

Tudo roda local e privado: nada sai da sua máquina.`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara201 " + versao)
	case "demo":
		fmt.Print(DemoTexto())
	case "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara201 analisar <arquivo.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler arquivo:", err)
			os.Exit(1)
		}
		var e Entrada
		if err := json.Unmarshal(dados, &e); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		fmt.Print(Formatar(Analisar(e)))
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) >= 2 {
			saida = args[1]
		}
		if err := os.WriteFile(saida, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao escrever gráfico:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", saida)
	case "serve":
		if err := Servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		uso()
		os.Exit(2)
	}
}
