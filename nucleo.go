package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Entrada é a mensagem que a pessoa quer melhorar antes de enviar.
type Entrada struct {
	Canal        string `json:"canal"`
	Objetivo     string `json:"objetivo"`
	Destinatario string `json:"destinatario"`
	Texto        string `json:"texto"`
}

// Resultado traz os medidores, os achados e uma versão revisada.
type Resultado struct {
	Canal      string   `json:"canal"`
	Objetivo   string   `json:"objetivo"`
	Clareza    int      `json:"clareza"`
	Gentileza  int      `json:"gentileza"`
	Direcao    int      `json:"direcao"` // quão claro está o próximo passo
	Veredito   string   `json:"veredito"`
	Palavras   int      `json:"palavras"`
	Frases     int      `json:"frases"`
	LimiteCanal int     `json:"limite_canal"`
	Achados    []string `json:"achados"`
	Sugestoes  []string `json:"sugestoes"`
	Revisada   string   `json:"revisada"`
	Mascarados int      `json:"segredos_mascarados"`
}

// limites ideais (caracteres) por canal — acima disso a mensagem cansa.
var limitesCanal = map[string]int{
	"whatsapp": 420,
	"telegram": 500,
	"slack":    600,
	"sms":      160,
	"email":    1200,
	"teams":    600,
}

var (
	reSegredoKV   = regexp.MustCompile(`(?i)\b(senha|token|api[_-]?key|segredo|secret)\s*[:=]\s*\S+`)
	reSegredoSk   = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}\b`)
	reBearer      = regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._-]{8,}`)
	reEspacos     = regexp.MustCompile(`\s+`)
	reExclamacoes = regexp.MustCompile(`!{2,}`)
	rePrazo       = regexp.MustCompile(`(?i)\b(hoje|amanhã|amanha|segunda|terça|terca|quarta|quinta|sexta|sábado|sabado|domingo|\d{1,2}h(\d{2})?|\d{1,2}/\d{1,2}|até o fim|prazo)\b`)
)

// Mascarar troca segredos por ••• e devolve quantos foram escondidos.
// O agente nunca ecoa senha/token por inteiro, nem na versão revisada.
func Mascarar(s string) (string, int) {
	n := 0
	contar := func(re *regexp.Regexp, txt, troca string) string {
		return re.ReplaceAllStringFunc(txt, func(m string) string {
			n++
			if troca == "" { // mantém o rótulo, esconde só o valor
				if i := strings.IndexAny(m, ":="); i >= 0 {
					return m[:i+1] + " •••"
				}
			}
			return troca
		})
	}
	s = contar(reSegredoKV, s, "")
	s = contar(reSegredoSk, s, "•••")
	s = contar(reBearer, s, "Bearer •••")
	return s, n
}

var palavrasVagas = []string{"coisa", "negócio", "negocio", "isso aí", "isso ai", "aquele negócio", "depois a gente vê", "depois a gente ve", "qualquer hora", "um dia desses", "talvez", "mais ou menos", "tipo assim"}
var termosDuros = []string{"urgente!!!", "agora!", "quero agora", "faça isso já", "faca isso ja", "você nunca", "voce nunca", "você sempre", "voce sempre", "obrigação sua", "não é problema meu", "nao e problema meu", "absurdo", "incompetente"}
var termosGentis = []string{"por favor", "obrigado", "obrigada", "pode me ajudar", "você consegue", "voce consegue", "quando puder", "sem pressa", "agradeço", "agradeco", "bom dia", "boa tarde", "boa noite", "oi,", "olá", "ola"}
var verbosAcao = []string{"enviar", "envie", "confirmar", "confirme", "revisar", "revise", "assinar", "assine", "ligar", "ligue", "responder", "responda", "aprovar", "aprove", "agendar", "agende", "verificar", "verifique", "pagar", "pague", "entregar", "entregue"}

func contemAlgum(texto string, termos []string) []string {
	var achados []string
	for _, t := range termos {
		if strings.Contains(texto, t) {
			achados = append(achados, t)
		}
	}
	return achados
}

func limitar(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func contarFrases(texto string) int {
	n := 0
	for _, r := range texto {
		if r == '.' || r == '!' || r == '?' {
			n++
		}
	}
	if n == 0 && strings.TrimSpace(texto) != "" {
		return 1
	}
	return n
}

func maiusculasExcessivas(texto string) bool {
	letras, maiusculas := 0, 0
	for _, r := range texto {
		if unicode.IsLetter(r) {
			letras++
			if unicode.IsUpper(r) {
				maiusculas++
			}
		}
	}
	return letras >= 12 && maiusculas*100/letras > 60
}

// Analisar pontua clareza, gentileza e direção e monta a versão revisada.
func Analisar(e Entrada) Resultado {
	canal := strings.ToLower(strings.TrimSpace(e.Canal))
	if canal == "" {
		canal = "whatsapp"
	}
	limite, ok := limitesCanal[canal]
	if !ok {
		limite = 500
	}
	objetivo := strings.ToLower(strings.TrimSpace(e.Objetivo))
	if objetivo == "" {
		objetivo = "pedido"
	}
	textoLimpo, mascarados := Mascarar(strings.TrimSpace(e.Texto))
	baixo := strings.ToLower(textoLimpo)
	palavras := len(strings.Fields(textoLimpo))
	frases := contarFrases(textoLimpo)

	clareza, gentileza, direcao := 82, 72, 55
	var achados, sugestoes []string

	if palavras == 0 {
		clareza, gentileza, direcao = 0, 0, 0
		achados = append(achados, "mensagem vazia")
		sugestoes = append(sugestoes, "escreva o pedido em uma frase curta e direta")
	}
	if len([]rune(textoLimpo)) > limite {
		clareza -= 18
		achados = append(achados, "longa demais para o canal")
		sugestoes = append(sugestoes, "corte para caber no canal ou divida em duas mensagens")
	}
	if frases > 0 && palavras/frases > 28 {
		clareza -= 14
		achados = append(achados, "frases muito longas")
		sugestoes = append(sugestoes, "quebre frases com mais de 28 palavras")
	}
	if vagas := contemAlgum(baixo, palavrasVagas); len(vagas) > 0 {
		clareza -= 8 * len(vagas)
		achados = append(achados, "termos vagos: "+strings.Join(vagas, ", "))
		sugestoes = append(sugestoes, "troque termos vagos pelo nome concreto da coisa/prazo")
	}
	if duros := contemAlgum(baixo, termosDuros); len(duros) > 0 {
		gentileza -= 16 * len(duros)
		achados = append(achados, "tom duro: "+strings.Join(duros, ", "))
		sugestoes = append(sugestoes, "troque ordens e absolutos (sempre/nunca) por pedido com prazo")
	}
	if maiusculasExcessivas(textoLimpo) {
		gentileza -= 20
		clareza -= 6
		achados = append(achados, "CAIXA ALTA em excesso (parece grito)")
		sugestoes = append(sugestoes, "escreva em caixa normal; destaque só a palavra-chave")
	}
	if reExclamacoes.MatchString(textoLimpo) {
		gentileza -= 8
		achados = append(achados, "exclamações repetidas")
	}
	if gentis := contemAlgum(baixo, termosGentis); len(gentis) > 0 {
		gentileza += 7 * len(gentis)
	} else if palavras > 0 {
		sugestoes = append(sugestoes, "abra com saudação e feche agradecendo")
	}
	if acoes := contemAlgum(baixo, verbosAcao); len(acoes) > 0 {
		direcao += 22
		clareza += 6
	} else if palavras > 0 {
		achados = append(achados, "nenhum verbo de ação claro")
		sugestoes = append(sugestoes, "diga a ação esperada: enviar, confirmar, revisar…")
	}
	if rePrazo.MatchString(baixo) {
		direcao += 20
		clareza += 5
	} else if objetivo == "pedido" && palavras > 0 {
		achados = append(achados, "sem prazo")
		sugestoes = append(sugestoes, "acrescente um prazo concreto (ex.: até amanhã às 10h)")
	}
	if strings.Contains(textoLimpo, "?") {
		direcao += 8
	}
	if mascarados > 0 {
		achados = append(achados, "segredo detectado e mascarado na saída")
		sugestoes = append(sugestoes, "não envie senha/token por mensagem; use um cofre de senhas")
	}

	clareza = limitar(clareza, 0, 100)
	gentileza = limitar(gentileza, 0, 100)
	direcao = limitar(direcao, 0, 100)
	media := (clareza + gentileza + direcao) / 3
	veredito := "pronta para enviar"
	switch {
	case palavras == 0:
		veredito = "nada para analisar ainda"
	case media < 50:
		veredito = "reescrever antes de enviar"
	case media < 72:
		veredito = "quase lá — ajuste os pontos abaixo"
	}
	if achados == nil {
		achados = []string{"nenhum problema detectado"}
	}
	if sugestoes == nil {
		sugestoes = []string{"pode enviar como está"}
	}
	sort.Strings(achados)
	return Resultado{
		Canal: canal, Objetivo: objetivo, Clareza: clareza, Gentileza: gentileza,
		Direcao: direcao, Veredito: veredito, Palavras: palavras, Frases: frases,
		LimiteCanal: limite, Achados: achados, Sugestoes: sugestoes,
		Revisada: Revisar(e, textoLimpo), Mascarados: mascarados,
	}
}

var suavizacoes = []struct{ de, para string }{
	{"você nunca manda", "nas últimas vezes você não conseguiu enviar"},
	{"quero agora", "você consegue me enviar quando puder"},
	{"faça isso já", "você pode fazer isso, por favor"},
	{"faca isso ja", "você pode fazer isso, por favor"},
	{"você nunca", "nas últimas vezes você não conseguiu"},
	{"voce nunca", "nas últimas vezes você não conseguiu"},
	{"você sempre", "com frequência você"},
	{"voce sempre", "com frequência você"},
	{"depois a gente vê", "definimos um prazo juntos"},
	{"depois a gente ve", "definimos um prazo juntos"},
	{"qualquer hora", "até amanhã às 10h"},
	{"urgente!!!", "prioritário, por favor"},
}

// Revisar aplica suavizações determinísticas, saudação e pontuação final.
func Revisar(e Entrada, textoLimpo string) string {
	t := reEspacos.ReplaceAllString(strings.TrimSpace(textoLimpo), " ")
	if t == "" {
		return ""
	}
	baixo := strings.ToLower(t)
	for _, s := range suavizacoes {
		if i := strings.Index(baixo, s.de); i >= 0 {
			t = t[:i] + s.para + t[i+len(s.de):]
			baixo = strings.ToLower(t)
		}
	}
	t = reExclamacoes.ReplaceAllString(t, "!")
	if maiusculasExcessivas(t) {
		t = strings.ToLower(t)
	}
	// primeira letra maiúscula
	r := []rune(t)
	r[0] = unicode.ToUpper(r[0])
	t = string(r)
	// saudação com nome, se ainda não houver
	dest := strings.TrimSpace(e.Destinatario)
	baixo = strings.ToLower(t)
	temSaudacao := strings.HasPrefix(baixo, "oi") || strings.HasPrefix(baixo, "olá") ||
		strings.HasPrefix(baixo, "ola") || strings.HasPrefix(baixo, "bom dia") ||
		strings.HasPrefix(baixo, "boa tarde") || strings.HasPrefix(baixo, "boa noite")
	if dest != "" && !temSaudacao {
		// nome do destinatário também passa pelo mascaramento
		destLimpo, _ := Mascarar(dest)
		t = "Oi, " + destLimpo + "! " + t
		baixo = strings.ToLower(t)
	}
	if !strings.HasSuffix(t, ".") && !strings.HasSuffix(t, "!") && !strings.HasSuffix(t, "?") {
		t += "."
	}
	if !strings.Contains(baixo, "obrigad") && strings.ToLower(strings.TrimSpace(e.Objetivo)) != "aviso" {
		t += " Obrigado!"
	}
	return t
}
