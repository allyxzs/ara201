package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"agente":"ara201"`) ||
		!strings.Contains(rec.Body.String(), `"porta":2010`) {
		t.Fatalf("health inesperado: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Canal != "whatsapp" {
		t.Fatalf("demo API inválida: %v %+v", err, r)
	}
}

func TestAnalisarAPI(t *testing.T) {
	corpo := `{"canal":"sms","objetivo":"pedido","destinatario":"João","texto":"pode confirmar até sexta? obrigado"}`
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo)))
	var r Resultado
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &r) != nil || r.Direcao < 70 {
		t.Fatalf("POST analisar falhou: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAnalisarAPIRejeitaGETEJSONRuim(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET deveria ser 405, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON ruim deveria ser 400, veio %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Mensagens Claras") ||
		!strings.Contains(rec.Body.String(), "pilula") {
		t.Fatalf("página inesperada: %d", rec.Code)
	}
}
