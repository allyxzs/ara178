package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(metodo, caminho, corpo string) *httptest.ResponseRecorder {
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := requisitar("GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara178" || corpo["porta"] != float64(1780) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPagina(t *testing.T) {
	rec := requisitar("GET", "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Planta da casa") {
		t.Fatalf("página %d sem planta", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "profissional habilitado") {
		t.Fatal("página sem ressalva de segurança")
	}
}

func TestDemoAPI(t *testing.T) {
	rec := requisitar("GET", "/api/demo", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "nota_casa") {
		t.Fatalf("demo api %d", rec.Code)
	}
}

func TestAvaliarAPI(t *testing.T) {
	rec := requisitar("POST", "/api/avaliar",
		`{"referencia":"2026-12-16","comodos":[{"comodo":"banheiro","feitas":{"ralo-box":"2026-12-10"}}]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Banheiro") {
		t.Fatalf("avaliar %d: %s", rec.Code, rec.Body.String())
	}
	ruim := requisitar("POST", "/api/avaliar", `{"referencia":"x","comodos":[]}`)
	if ruim.Code != http.StatusBadRequest {
		t.Fatalf("avaliar inválido deveria ser 400, veio %d", ruim.Code)
	}
}

func TestDiagnosticarAPI(t *testing.T) {
	rec := requisitar("POST", "/api/diagnosticar", `{"sintoma":"cheiro-de-gas"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "emergencia") {
		t.Fatalf("diagnosticar %d: %s", rec.Code, rec.Body.String())
	}
	if requisitar("GET", "/api/diagnosticar", "").Code != http.StatusMethodNotAllowed {
		t.Fatal("GET em diagnosticar deveria ser 405")
	}
	if requisitar("GET", "/nada", "").Code != http.StatusNotFound {
		t.Fatal("rota desconhecida deveria ser 404")
	}
}
