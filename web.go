package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NovoMux monta as rotas locais (testável sem abrir porta).
func NovoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara201", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, Analisar(EntradaDemo()))
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "corpo ilegível"})
			return
		}
		var e Entrada
		if err := json.Unmarshal(corpo, &e); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido"})
			return
		}
		escreverJSON(w, http.StatusOK, Analisar(e))
	})
	return mux
}

// Servir escuta somente em 127.0.0.1 — local e privado por construção.
func Servir(p int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", p)
	fmt.Println("ARA 201 · Mensagens Claras em http://" + endereco + " (Ctrl+C para parar)")
	return http.ListenAndServe(endereco, NovoMux())
}
