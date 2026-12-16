# ARA 201 · Mensagens Claras

![Demonstração do ARA 201](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="120" alt="Logo do ARA 201"></p>

> **Diretas e gentis, em qualquer canal.** Antes de apertar “enviar”, veja se a mensagem está clara, gentil e com próximo passo óbvio — e receba uma versão revisada na hora.

O ARA 201 é um agente **local e privado** da família ARA (Comunicação & Comunidades). Ele roda só na sua máquina, em `127.0.0.1:2010`, sem rede externa, sem CDN, sem telemetria e sem dependências além da biblioteca padrão do Go. Nada do que você escreve sai do seu computador.

## O que ele faz

- **Três medidores** (0–100): **Clareza** (termos vagos, frases longas, tamanho para o canal), **Gentileza** (ordens, absolutos “sempre/nunca”, CAIXA ALTA, exclamações repetidas × saudações e agradecimentos) e **Direção** (verbo de ação + prazo concreto + pergunta).
- **Limite ideal por canal**: WhatsApp, Telegram, Slack, SMS, e-mail e Teams — a mesma mensagem pode estar ótima no e-mail e longa demais no SMS.
- **Versão revisada determinística**: suaviza ordens e absolutos, acrescenta saudação com o nome, pontuação final e agradecimento.
- **Segredos mascarados**: senha, token ou `sk-…` colados na mensagem são escondidos (`•••`) em toda a saída — o agente nunca ecoa o valor inteiro e ainda avisa para usar um cofre de senhas.
- **Página escura premium**: preto com verde-lima neon, pílulas de canal, medidores circulares grandes e cartões de vidro arredondados.

![Print da interface](assets/print.png)

![Gráfico dos medidores da demo](assets/grafico.svg)

## Exemplo conferido (demo)

```console
$ ./bin/ara201 demo
Demo determinística (dados fictícios, referência fixa 2026-12-16)
Mensagem original: você nunca manda aquele negócio, quero agora qualquer hora

ARA 201 · Mensagens Claras — canal whatsapp (limite ideal 420 caracteres)
Clareza 58/100 · Gentileza 40/100 · Direção 55/100 → quase lá — ajuste os pontos abaixo
Palavras: 9 · Frases: 1 · Segredos mascarados: 0
Achados:
  - nenhum verbo de ação claro
  - sem prazo
  - termos vagos: negócio, aquele negócio, qualquer hora
  - tom duro: quero agora, você nunca
Sugestões:
  - troque termos vagos pelo nome concreto da coisa/prazo
  - troque ordens e absolutos (sempre/nunca) por pedido com prazo
  - abra com saudação e feche agradecendo
  - diga a ação esperada: enviar, confirmar, revisar…
  - acrescente um prazo concreto (ex.: até amanhã às 10h)
Versão revisada: Oi, Marina! Nas últimas vezes você não conseguiu enviar aquele negócio, você consegue me enviar quando puder até amanhã às 10h. Obrigado!
```

## Como rodar

Requer Go 1.22+ apenas para compilar (o lançador compila na primeira chamada).

```console
./bin/ara201 demo                              # demonstração offline
./bin/ara201 analisar exemplo/mensagem.json    # analisa um JSON {"canal","objetivo","destinatario","texto"}
./bin/ara201 grafico assets/grafico.svg        # regenera o gráfico (determinístico)
./bin/ara201 serve                             # página em http://127.0.0.1:2010
./bin/ara201 --version
make check                                     # testes + gráfico byte a byte + demo + exemplo
```

## API local (JSON)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara201","porta":2010}` |
| `GET /api/demo` | resultado da análise da mensagem de demonstração |
| `POST /api/analisar` | corpo `{"canal","objetivo","destinatario","texto"}` → medidores, achados, sugestões e versão revisada |

## Testes

13 testes (`go test ./...`): mensagem boa × dura/vaga, mascaramento de segredos, limite por canal, CAIXA ALTA, mensagem vazia, demo e gráfico determinísticos, e servidor (health, demo, POST, rejeições e página). CI em `ubuntu-24.04` roda testes, demo, exemplo e confere o gráfico byte a byte.

## Privacidade e limites honestos

- Tudo é simulação/análise local: o agente **não envia** mensagem nenhuma para canal algum. Enviar continua sendo você, no seu aplicativo.
- Os medidores são heurísticas de texto em português, não um julgamento da sua relação com a pessoa. Use como um segundo olhar, não como verdade absoluta.
- A versão revisada é um rascunho: confira nomes, prazos e fatos antes de enviar.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
