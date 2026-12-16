package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, b := rodarDemo(), rodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"Nota da casa:", "Cozinha", "Torneira pingando", "Ressalva:"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("demo sem %q", trecho)
		}
	}
}

func TestAvaliacaoDemo(t *testing.T) {
	av := demoAvaliacao()
	if len(av.Comodos) != 6 {
		t.Fatalf("esperava 6 cômodos, veio %d", len(av.Comodos))
	}
	if av.NotaCasa < 0 || av.NotaCasa > 100 {
		t.Fatalf("nota fora da faixa: %d", av.NotaCasa)
	}
	if av.NuncaFeitas == 0 || av.Vencidas == 0 {
		t.Fatalf("demo deveria ter vencidas e nunca feitas: %+v", av)
	}
	if len(av.Proximas) == 0 || len(av.Proximas) > 5 {
		t.Fatalf("próximas inesperadas: %v", av.Proximas)
	}
	if len(av.Diagnosticos) != 2 {
		t.Fatalf("esperava 2 diagnósticos, veio %d", len(av.Diagnosticos))
	}
}

func TestSituacoes(t *testing.T) {
	av, err := avaliar(Entrada{
		Referencia: "2026-12-16",
		Comodos: []ComodoEntrada{{Comodo: "quarto", Feitas: map[string]string{
			"colchao":    "2026-12-01", // 90d -> em dia
			"ventilacao": "2026-11-20", // 30d -> vence em 4 dias
			// guarda-roupa ausente -> nunca feita
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sit := map[string]string{}
	for _, tf := range av.Comodos[0].Tarefas {
		sit[tf.ID] = tf.Situacao
	}
	if sit["colchao"] != "em_dia" || sit["ventilacao"] != "vence_logo" || sit["guarda-roupa"] != "nunca_feita" {
		t.Fatalf("situações erradas: %v", sit)
	}
}

func TestVencida(t *testing.T) {
	av, err := avaliar(Entrada{
		Referencia: "2026-12-16",
		Comodos: []ComodoEntrada{{Comodo: "cozinha", Feitas: map[string]string{
			"filtro-coifa": "2026-10-01", // 30d -> vencida
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if av.Vencidas != 1 {
		t.Fatalf("esperava 1 vencida, veio %d", av.Vencidas)
	}
}

func TestErrosDeEntrada(t *testing.T) {
	casos := []Entrada{
		{Referencia: "16/12/2026", Comodos: []ComodoEntrada{{Comodo: "sala"}}},
		{Referencia: "2026-12-16"},
		{Referencia: "2026-12-16", Comodos: []ComodoEntrada{{Comodo: "garagem"}}},
		{Referencia: "2026-12-16", Comodos: []ComodoEntrada{{Comodo: "sala", Feitas: map[string]string{"janelas": "ontem"}}}},
		{Referencia: "2026-12-16", Comodos: []ComodoEntrada{{Comodo: "sala", Feitas: map[string]string{"janelas": "2027-01-01"}}}},
		{Referencia: "2026-12-16", Comodos: []ComodoEntrada{{Comodo: "sala"}}, Sintomas: []string{"fantasma"}},
	}
	for i, c := range casos {
		if _, err := avaliar(c); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
	if _, err := avaliarJSON([]byte("{quebrado")); err == nil {
		t.Fatal("JSON quebrado deveria falhar")
	}
	if _, err := avaliarJSON([]byte(`{"referencia":"2026-12-16","comodos":[{"comodo":"sala"}],"extra":1}`)); err == nil {
		t.Fatal("campo desconhecido deveria falhar")
	}
}

func TestDiagnosticosSeguranca(t *testing.T) {
	// Eletricidade, gás e estrutura nunca são "você pode".
	for _, id := range []string{"disjuntor-desarmando", "cheiro-de-gas", "trinca-parede", "vazamento-cano"} {
		d, err := diagnosticar(id)
		if err != nil {
			t.Fatal(err)
		}
		if d.VocePode {
			t.Fatalf("%s não pode ser faça-você-mesmo", id)
		}
		if len(d.Passos) == 0 || d.ChameProfissional == "" {
			t.Fatalf("%s incompleto", id)
		}
	}
	gas, _ := diagnosticar("cheiro-de-gas")
	if gas.Gravidade != "emergencia" {
		t.Fatalf("gás deveria ser emergência, veio %s", gas.Gravidade)
	}
	if _, err := diagnosticar("nada"); err == nil {
		t.Fatal("sintoma desconhecido deveria falhar")
	}
	if len(sintomasValidos()) != 9 {
		t.Fatalf("esperava 9 sintomas, veio %d", len(sintomasValidos()))
	}
}

func TestCatalogoCoerente(t *testing.T) {
	vistos := map[string]bool{}
	for _, c := range catalogo {
		if len(c.Tarefas) == 0 {
			t.Fatalf("cômodo %s sem tarefas", c.ID)
		}
		for _, tf := range c.Tarefas {
			if vistos[tf.ID] {
				t.Fatalf("tarefa duplicada %s", tf.ID)
			}
			vistos[tf.ID] = true
			if tf.CadaDias <= 0 || (tf.Nivel != "basico" && tf.Nivel != "profissional") {
				t.Fatalf("tarefa inválida %+v", tf)
			}
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b || !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "Cozinha") {
		t.Fatal("grafico inválido ou não determinístico")
	}
}
