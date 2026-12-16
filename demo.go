package main

import "fmt"

// Demo determinística offline: casa fictícia, referência fixa.

func entradaDemo() Entrada {
	return Entrada{
		Referencia: "2026-12-16",
		Comodos: []ComodoEntrada{
			{Comodo: "cozinha", Feitas: map[string]string{
				"filtro-coifa": "2026-11-20", "geladeira-borracha": "2026-10-01",
				"ralo-pia": "2026-09-10", "fogao-bocas": "2026-12-01",
			}},
			{Comodo: "banheiro", Feitas: map[string]string{
				"rejunte": "2026-06-01", "ralo-box": "2026-12-10",
				"caixa-descarga": "2026-08-15",
			}},
			{Comodo: "sala", Feitas: map[string]string{
				"janelas": "2026-07-01", "paredes": "2026-11-01",
			}},
			{Comodo: "quarto", Feitas: map[string]string{
				"colchao": "2026-11-15", "guarda-roupa": "2026-08-01", "ventilacao": "2026-12-05",
			}},
			{Comodo: "area-servico", Feitas: map[string]string{
				"maquina-filtro": "2026-11-01", "mangueiras": "2026-05-01", "tanque-ralo": "2026-10-20",
			}},
			{Comodo: "geral", Feitas: map[string]string{
				"extintor": "2026-09-01", "caixa-agua": "2026-05-20",
			}},
		},
		Sintomas: []string{"torneira-pingando", "disjuntor-desarmando"},
	}
}

func demoAvaliacao() Avaliacao {
	av, err := avaliar(entradaDemo())
	if err != nil {
		panic(err) // demo é fixa e testada
	}
	return av
}

func rodarDemo() string {
	av := demoAvaliacao()
	s := "ARA 178 — Casa & Manutenção · demo (casa fictícia, referência 2026-12-16)\n"
	s += fmt.Sprintf("Nota da casa: %d/100 · vencidas %d · nunca feitas %d · vencem em até 14 dias %d\n\n",
		av.NotaCasa, av.Vencidas, av.NuncaFeitas, av.VencemLogo)
	for _, c := range av.Comodos {
		s += fmt.Sprintf("%s — nota %d/100\n", c.Nome, c.Nota)
		for _, t := range c.Tarefas {
			extra := ""
			switch t.Situacao {
			case "vencida":
				extra = fmt.Sprintf(" (venceu em %s, há %d dias)", t.VenceEm, -t.DiasRestantes)
			case "vence_logo":
				extra = fmt.Sprintf(" (vence em %s, em %d dias)", t.VenceEm, t.DiasRestantes)
			case "em_dia":
				extra = fmt.Sprintf(" (próxima em %s)", t.VenceEm)
			case "nunca_feita":
				extra = " (sem registro)"
			}
			selo := ""
			if t.Nivel == "profissional" {
				selo = " [profissional]"
			}
			s += fmt.Sprintf("  %-12s %s%s%s\n", t.Situacao, t.Descricao, extra, selo)
		}
	}
	s += "\nMais urgentes:\n"
	for _, p := range av.Proximas {
		s += "  • " + p + "\n"
	}
	for _, d := range av.Diagnosticos {
		quem := "você pode fazer"
		if !d.VocePode {
			quem = "NÃO faça você — profissional"
		}
		s += fmt.Sprintf("\nDiagnóstico: %s (gravidade %s; %s)\n", d.Titulo, d.Gravidade, quem)
		for i, p := range d.Passos {
			s += fmt.Sprintf("  %d. %s\n", i+1, p)
		}
		s += "  Chame profissional: " + d.ChameProfissional + "\n"
	}
	s += "\nRessalva: " + ressalva + "\n"
	return s
}
