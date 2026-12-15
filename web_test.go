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
	NovoServidor().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara513" || corpo["porta"] != float64(5130) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resumo
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Total != 5 || r.ValorMensalAtivo != 21040 || !strings.Contains(r.Ressalva, "assessoria jurídica") {
		t.Fatalf("demo da API inesperada: %+v", r)
	}
}

func TestAPIAnalisarPost(t *testing.T) {
	corpo := `{"referencia":"2027-01-01","carteira":{"empresa":"Teste","contratos":[
		{"id":"A1","titulo":"Hospedagem","contraparte":"Nuvem X","tipo":"serviço",
		 "inicio":"2026-01-01","vencimento":"2027-01-20","valorMensal":500,
		 "renovacaoAutomatica":true,"avisoPrevioDias":30,
		 "clausulas":[{"titulo":"SLA","resumo":"99,9%"}]}]}}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(corpo))
	NovoServidor().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var r Resumo
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Contratos) != 1 || r.Contratos[0].Situacao != "vence em breve" ||
		r.Contratos[0].DiasParaVencer != 19 || r.Contratos[0].DataLimiteAviso != "2026-12-21" {
		t.Fatalf("análise inesperada: %+v", r.Contratos)
	}
}

func TestAPIAnalisarErros(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET deveria dar 405, deu %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader("{quebrado"))
	NovoServidor().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado deveria dar 400, deu %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/analisar",
		strings.NewReader(`{"carteira":{"contratos":[{"titulo":"X"}]}}`))
	NovoServidor().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("contrato inválido deveria dar 400, deu %d", rec.Code)
	}
}

func TestPaginaMesaDeAssinatura(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"Contratos Comerciais", "lacre", "caneta", "assinatura",
		"não é assessoria jurídica nem gera minuta", "127.0.0.1:5130"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria dar 404, deu %d", rec.Code)
	}
}
