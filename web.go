package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor local: só 127.0.0.1:1780, corpo limitado, sem rede externa.

const maxCorpo = 1 << 20
const portaPadrao = 1780

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/avaliar", apiAvaliar)
	mux.HandleFunc("/api/diagnosticar", apiDiagnosticar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 178 — Casa & Manutenção em http://127.0.0.1:%d (só nesta máquina; Ctrl+C encerra)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"ok": false, "erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method == permitido {
		return true
	}
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta casa")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML()))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara178", "porta": portaPadrao,
		"nome": "Casa & Manutenção", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	sintomas := []map[string]string{}
	for _, id := range sintomasValidos() {
		d, _ := diagnosticar(id)
		sintomas = append(sintomas, map[string]string{"id": id, "titulo": d.Titulo})
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "entrada": entradaDemo(), "avaliacao": demoAvaliacao(), "sintomas": sintomas,
	})
}

func lerCorpo(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo inválido ou maior que 1 MiB")
		return nil, false
	}
	return dados, true
}

func apiAvaliar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, ok := lerCorpo(w, r)
	if !ok {
		return
	}
	av, err := avaliarJSON(dados)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, av)
}

func apiDiagnosticar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, ok := lerCorpo(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Sintoma string `json:"sintoma"`
	}
	if err := json.Unmarshal(dados, &corpo); err != nil || corpo.Sintoma == "" {
		erroJSON(w, http.StatusBadRequest, `informe {"sintoma":"torneira-pingando"}`)
		return
	}
	d, err := diagnosticar(corpo.Sintoma)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, d)
}
