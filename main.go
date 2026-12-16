package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 178 — Casa & Manutenção
A planta da sua casa com checklist por cômodo e diagnóstico guiado.

Uso:
  ara178 demo                          casa fictícia determinística (referência 2026-12-16)
  ara178 avaliar <arquivo.json>        nota da casa, vencimentos e urgências do seu JSON
  ara178 diagnosticar <sintoma>        passo a passo seguro (ex.: torneira-pingando)
  ara178 sintomas                      lista os sintomas diagnosticáveis
  ara178 serve [porta]                 planta web em http://127.0.0.1:1780
  ara178 grafico [arquivo]             nota por cômodo em SVG (padrão: assets/grafico.svg)
  ara178 --version                     mostra a versão
  ara178 help                          esta ajuda

Limite do faça-você-mesmo: eletricidade, gás e estrutura são sempre de
profissional habilitado. Cheiro de gás é emergência: saia e ligue 193.
Tudo roda local e privado, sem rede externa.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 178 Casa & Manutenção %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "sintomas":
		for _, id := range sintomasValidos() {
			d, _ := diagnosticar(id)
			quem := "você pode"
			if !d.VocePode {
				quem = "profissional"
			}
			fmt.Printf("%-24s %s (gravidade %s; %s)\n", id, d.Titulo, d.Gravidade, quem)
		}
	case "diagnosticar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o sintoma (veja: ara178 sintomas)")
			os.Exit(2)
		}
		d, err := diagnosticar(args[1])
		if err != nil {
			falhar(err)
		}
		quem := "você pode fazer"
		if !d.VocePode {
			quem = "NÃO faça você — profissional"
		}
		fmt.Printf("%s (gravidade %s; %s)\n", d.Titulo, d.Gravidade, quem)
		for i, p := range d.Passos {
			fmt.Printf("  %d. %s\n", i+1, p)
		}
		fmt.Println("Chame profissional:", d.ChameProfissional)
		fmt.Println("\nRessalva:", ressalva)
	case "avaliar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo JSON (ex.: exemplo/casa-exemplo.json)")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		av, err := avaliarJSON(dados)
		if err != nil {
			falhar(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(av); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", strings.Join(args, " "), ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
