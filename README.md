# ARA 178 · Casa & Manutenção

![Demonstração do ARA 178](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 178" width="120">

**A planta da sua casa com o checklist de cada cômodo — e o limite claro do “faça você mesmo”.**

O ARA 178 é um agente local e privado da família ARA (Fundamentos &
Aprendizado) para reparos básicos e segurança doméstica. Ele organiza a
manutenção preventiva por cômodo (cozinha, banheiro, sala, quarto, área de
serviço e casa toda), calcula vencimentos e uma nota da casa, e traz um
diagnóstico guiado de problemas comuns — sempre dizendo, sem rodeio, o que
é reparo seu e o que é de profissional.

> ⚠️ **Ressalva de segurança:** eletricidade (quadro, fiação, tomadas), gás
> (registro, mangueira, aquecedor) e estrutura (trincas largas, laje,
> telhado) são **sempre de profissional habilitado**. Cheiro de gás é
> emergência: saia do imóvel e ligue **193**. Este agente orienta reparos
> básicos e de baixo risco; ele não substitui eletricista, encanador de
> rede de gás ou engenheiro.

![Tela do ARA 178: planta da casa e checklist](assets/print.png)

## O que ele faz

- **Checklist por cômodo** com 21 tarefas preventivas, frequência em dias,
  dica prática e selo de nível (`basico` ou `profissional`).
- **Nota da casa (0–100)** e nota por cômodo a partir das datas em que cada
  tarefa foi feita: em dia, vence em até 14 dias, vencida ou nunca feita.
- **Lista de urgências**: as 5 pendências mais críticas, ordenadas.
- **Diagnóstico guiado** de 9 sintomas (torneira pingando, ralo lento,
  porta rangendo, mofo, descarga vazando, disjuntor desarmando, cheiro de
  gás, trinca na parede, vazamento em cano) com gravidade, passo a passo
  seguro e o critério exato para chamar profissional.
- **Interface web** em grafite e âmbar: planta da casa clicável, checklist
  interativo que recalcula a nota ao marcar tarefas e aba de diagnóstico.

## Exemplo conferido (demo)

```console
$ ./bin/ara178 demo
ARA 178 — Casa & Manutenção · demo (casa fictícia, referência 2026-12-16)
Nota da casa: 49/100 · vencidas 6 · nunca feitas 4 · vencem em até 14 dias 3

Cozinha — nota 60/100
  vence_logo   Limpar/trocar filtro da coifa ou exaustor (vence em 2026-12-20, em 4 dias)
  vence_logo   Conferir borracha de vedação da geladeira (vence em 2026-12-30, em 14 dias)
  vencida      Limpar sifão e ralo da pia (venceu em 2026-12-09, há 7 dias)
  em_dia       Limpar bocas e conferir chama do fogão (próxima em 2026-12-31)
...
Diagnóstico: Disjuntor desarmando (gravidade alta; NÃO faça você — profissional)
```

A demo é determinística e offline, com casa fictícia e data de referência
fixa (2026-12-16).

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```console
./bin/ara178 demo                                # demonstração offline
./bin/ara178 avaliar exemplo/casa-exemplo.json   # avalia o seu JSON
./bin/ara178 sintomas                            # sintomas diagnosticáveis
./bin/ara178 diagnosticar torneira-pingando      # passo a passo seguro
./bin/ara178 serve                               # http://127.0.0.1:1780
./bin/ara178 grafico                             # regenera assets/grafico.svg
make check                                       # testes + diff do gráfico
```

### Formato do JSON de avaliação

```json
{
  "referencia": "2026-12-16",
  "comodos": [
    {"comodo": "cozinha", "feitas": {"filtro-coifa": "2026-11-20"}},
    {"comodo": "banheiro", "feitas": {"ralo-box": "2026-12-10"}}
  ],
  "sintomas": ["ralo-lento"]
}
```

Cômodos válidos: `cozinha`, `banheiro`, `sala`, `quarto`, `area-servico`,
`geral`. As datas são a última vez que cada tarefa foi feita; tarefa sem
data conta como nunca feita.

## API local

Servidor só em `127.0.0.1:1780`, sem rede externa:

| Rota | Método | Descrição |
| --- | --- | --- |
| `/` | GET | planta da casa + checklist + diagnóstico |
| `/api/health` | GET | `{"ok":true,"agente":"ara178","porta":1780,...}` |
| `/api/demo` | GET | entrada e avaliação da casa de demonstração |
| `/api/avaliar` | POST | avalia o JSON da sua casa |
| `/api/diagnosticar` | POST | `{"sintoma":"torneira-pingando"}` → diagnóstico |

## Gráfico

![Nota por cômodo](assets/grafico.svg)

Gerado pelo próprio código (`./bin/ara178 grafico`), determinístico byte a
byte — o `make check` e o CI fazem diff.

## Testes

```console
make test    # go vet + go test ./... (13 testes)
make check   # testes + gráfico + demo + exemplo + diagnóstico
```

Os testes cobrem o núcleo (situações, vencimentos, erros de entrada,
fronteira de segurança dos diagnósticos), a demo/grafico determinísticos e
o servidor (health, página, demo, POSTs, 404/405).

## Privacidade

Tudo roda na sua máquina: servidor apenas em `127.0.0.1`, sem CDN, sem
telemetria, sem chamadas de rede. Os dados da sua casa nunca saem do seu
computador.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
