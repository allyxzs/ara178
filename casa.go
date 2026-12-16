package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Núcleo do ARA 178 — Casa & Manutenção.
// Checklist de manutenção por cômodo (frequências em dias, vencimentos,
// nota da casa) e diagnóstico guiado de reparos simples, com fronteira
// explícita: eletricidade, gás e estrutura são sempre de profissional.

type Tarefa struct {
	ID        string `json:"id"`
	Descricao string `json:"descricao"`
	CadaDias  int    `json:"cada_dias"`
	Nivel     string `json:"nivel"` // "basico" | "profissional"
	Dica      string `json:"dica"`
}

type ComodoCatalogo struct {
	ID      string   `json:"id"`
	Nome    string   `json:"nome"`
	Tarefas []Tarefa `json:"tarefas"`
}

var catalogo = []ComodoCatalogo{
	{ID: "cozinha", Nome: "Cozinha", Tarefas: []Tarefa{
		{ID: "filtro-coifa", Descricao: "Limpar/trocar filtro da coifa ou exaustor", CadaDias: 30, Nivel: "basico", Dica: "Filtro de alumínio vai na pia com água quente e detergente; filtro de carvão se troca."},
		{ID: "geladeira-borracha", Descricao: "Conferir borracha de vedação da geladeira", CadaDias: 90, Nivel: "basico", Dica: "Teste da folha de papel: se deslizar fácil com a porta fechada, a borracha cansou."},
		{ID: "ralo-pia", Descricao: "Limpar sifão e ralo da pia", CadaDias: 90, Nivel: "basico", Dica: "Balde embaixo, rosca do sifão na mão (sem ferramenta) e escova nos resíduos."},
		{ID: "fogao-bocas", Descricao: "Limpar bocas e conferir chama do fogão", CadaDias: 30, Nivel: "basico", Dica: "Chama azul e uniforme é o normal; chama amarela ou cheiro de gás = feche o registro e chame profissional."},
	}},
	{ID: "banheiro", Nome: "Banheiro", Tarefas: []Tarefa{
		{ID: "rejunte", Descricao: "Inspecionar rejunte e silicone do box", CadaDias: 180, Nivel: "basico", Dica: "Silicone escurecido ou descolado deixa a água entrar na parede; remova e reaplique."},
		{ID: "ralo-box", Descricao: "Limpar ralo do box e da pia", CadaDias: 30, Nivel: "basico", Dica: "Cabelo é o vilão nº 1 do ralo lento; luva e pinça resolvem em minutos."},
		{ID: "caixa-descarga", Descricao: "Conferir vazamento silencioso da descarga", CadaDias: 90, Nivel: "basico", Dica: "Corante na caixa: se colorir o vaso sem dar descarga, a vedação está vazando."},
		{ID: "chuveiro", Descricao: "Descalcificar crivo do chuveiro", CadaDias: 180, Nivel: "basico", Dica: "Saco com vinagre amarrado no crivo por 1h dissolve o calcário. Não mexa na fiação."},
	}},
	{ID: "sala", Nome: "Sala", Tarefas: []Tarefa{
		{ID: "tomadas", Descricao: "Inspecionar tomadas e espelhos (só olhar)", CadaDias: 180, Nivel: "profissional", Dica: "Tomada frouxa, escurecida ou quente ao toque: não abra — eletricidade é de profissional."},
		{ID: "janelas", Descricao: "Lubrificar trilhos e conferir vedação das janelas", CadaDias: 180, Nivel: "basico", Dica: "Trilho limpo + silicone spray; vedação ressecada se troca com fita autoadesiva."},
		{ID: "paredes", Descricao: "Procurar manchas, bolhas e trincas nas paredes", CadaDias: 180, Nivel: "basico", Dica: "Mancha que cresce indica infiltração; trinca larga ou diagonal pede avaliação estrutural."},
	}},
	{ID: "quarto", Nome: "Quarto", Tarefas: []Tarefa{
		{ID: "colchao", Descricao: "Girar/virar o colchão e aspirar", CadaDias: 90, Nivel: "basico", Dica: "Girar 180° a cada trimestre iguala o desgaste; confira a etiqueta do fabricante."},
		{ID: "guarda-roupa", Descricao: "Conferir dobradiças e corrediças do guarda-roupa", CadaDias: 180, Nivel: "basico", Dica: "Parafuso frouxo se reaperta na mão; corrediça pede pano seco, não óleo."},
		{ID: "ventilacao", Descricao: "Ventilar e conferir sinais de mofo atrás dos móveis", CadaDias: 30, Nivel: "basico", Dica: "Móvel encostado em parede externa fria é convite ao mofo; deixe 5 cm de respiro."},
	}},
	{ID: "area-servico", Nome: "Área de serviço", Tarefas: []Tarefa{
		{ID: "maquina-filtro", Descricao: "Limpar filtro e borracha da máquina de lavar", CadaDias: 30, Nivel: "basico", Dica: "Filtro embaixo, atrás da tampinha; borracha da porta seca após o uso evita mofo."},
		{ID: "mangueiras", Descricao: "Inspecionar mangueiras de entrada e saída", CadaDias: 180, Nivel: "basico", Dica: "Bolha, trinca ou rosca suando = troque a mangueira antes do alagamento."},
		{ID: "tanque-ralo", Descricao: "Limpar ralo e sifão do tanque", CadaDias: 90, Nivel: "basico", Dica: "Fiapo de roupa acumula no sifão; mesmo ritual do ralo da pia."},
	}},
	{ID: "geral", Nome: "Casa toda", Tarefas: []Tarefa{
		{ID: "extintor", Descricao: "Conferir validade e pressão do extintor", CadaDias: 180, Nivel: "profissional", Dica: "Manômetro no verde e lacre íntegro; recarga e inspeção são de empresa credenciada."},
		{ID: "caixa-agua", Descricao: "Limpeza da caixa d'água", CadaDias: 180, Nivel: "profissional", Dica: "A cada 6 meses, com registro fechado e sem entrar na caixa; empresa especializada é o caminho seguro."},
		{ID: "calhas", Descricao: "Limpar calhas e conferir telhado (do chão)", CadaDias: 180, Nivel: "profissional", Dica: "Nunca suba no telhado sem equipamento; observe do chão e chame profissional."},
		{ID: "quadro-eletrico", Descricao: "Revisão do quadro elétrico e disjuntores", CadaDias: 365, Nivel: "profissional", Dica: "Disjuntor desarmando com frequência é sintoma, não defeito do disjuntor: eletricista."},
	}},
}

func comodoPorID(id string) (ComodoCatalogo, bool) {
	for _, c := range catalogo {
		if c.ID == id {
			return c, true
		}
	}
	return ComodoCatalogo{}, false
}

type ComodoEntrada struct {
	Comodo string            `json:"comodo"`
	Feitas map[string]string `json:"feitas"` // tarefa id -> data AAAA-MM-DD da última vez
}

type Entrada struct {
	Referencia string          `json:"referencia"` // AAAA-MM-DD
	Comodos    []ComodoEntrada `json:"comodos"`
	Sintomas   []string        `json:"sintomas"`
}

type TarefaAvaliada struct {
	ID            string `json:"id"`
	Descricao     string `json:"descricao"`
	Nivel         string `json:"nivel"`
	Dica          string `json:"dica"`
	UltimaVez     string `json:"ultima_vez,omitempty"`
	VenceEm       string `json:"vence_em,omitempty"`
	DiasRestantes int    `json:"dias_restantes"`
	Situacao      string `json:"situacao"` // em_dia | vence_logo | vencida | nunca_feita
}

type ComodoAvaliado struct {
	Comodo  string           `json:"comodo"`
	Nome    string           `json:"nome"`
	Nota    int              `json:"nota"` // 0–100
	Tarefas []TarefaAvaliada `json:"tarefas"`
}

type Avaliacao struct {
	Referencia   string           `json:"referencia"`
	NotaCasa     int              `json:"nota_casa"`
	Comodos      []ComodoAvaliado `json:"comodos"`
	Vencidas     int              `json:"vencidas"`
	NuncaFeitas  int              `json:"nunca_feitas"`
	VencemLogo   int              `json:"vencem_logo"`
	Proximas     []string         `json:"proximas"` // descrições mais urgentes
	Diagnosticos []Diagnostico    `json:"diagnosticos,omitempty"`
	Ressalva     string           `json:"ressalva"`
}

const ressalva = "Reparos básicos e de baixo risco apenas. Eletricidade (quadro, fiação, tomadas), gás (registro, mangueira, aquecedor) e estrutura (trincas largas, laje, telhado) são sempre de profissional habilitado — na dúvida, não abra, não desmonte, chame quem sabe."

func parseData(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func avaliar(entrada Entrada) (Avaliacao, error) {
	ref, err := parseData(entrada.Referencia)
	if err != nil {
		return Avaliacao{}, fmt.Errorf("referencia inválida %q: use AAAA-MM-DD", entrada.Referencia)
	}
	if len(entrada.Comodos) == 0 {
		return Avaliacao{}, fmt.Errorf("informe ao menos um cômodo em \"comodos\"")
	}
	av := Avaliacao{Referencia: entrada.Referencia, Ressalva: ressalva}
	type urgente struct {
		dias int
		txt  string
	}
	var urgentes []urgente
	somaNotas := 0
	for _, ce := range entrada.Comodos {
		cat, ok := comodoPorID(ce.Comodo)
		if !ok {
			ids := make([]string, len(catalogo))
			for i, c := range catalogo {
				ids[i] = c.ID
			}
			return Avaliacao{}, fmt.Errorf("cômodo desconhecido %q (válidos: %s)", ce.Comodo, strings.Join(ids, ", "))
		}
		ca := ComodoAvaliado{Comodo: cat.ID, Nome: cat.Nome}
		pontos := 0
		for _, t := range cat.Tarefas {
			ta := TarefaAvaliada{ID: t.ID, Descricao: t.Descricao, Nivel: t.Nivel, Dica: t.Dica}
			ultima, feita := ce.Feitas[t.ID]
			if !feita || ultima == "" {
				ta.Situacao = "nunca_feita"
				ta.DiasRestantes = -9999
				av.NuncaFeitas++
				urgentes = append(urgentes, urgente{-9999, cat.Nome + ": " + t.Descricao + " (nunca registrada)"})
			} else {
				d, err := parseData(ultima)
				if err != nil {
					return Avaliacao{}, fmt.Errorf("data inválida em %s/%s: %q (use AAAA-MM-DD)", ce.Comodo, t.ID, ultima)
				}
				if d.After(ref) {
					return Avaliacao{}, fmt.Errorf("data futura em %s/%s: %s é depois da referência %s", ce.Comodo, t.ID, ultima, entrada.Referencia)
				}
				vence := d.AddDate(0, 0, t.CadaDias)
				ta.UltimaVez = ultima
				ta.VenceEm = vence.Format("2006-01-02")
				ta.DiasRestantes = int(vence.Sub(ref).Hours() / 24)
				switch {
				case ta.DiasRestantes < 0:
					ta.Situacao = "vencida"
					av.Vencidas++
					urgentes = append(urgentes, urgente{ta.DiasRestantes, fmt.Sprintf("%s: %s (vencida há %d dias)", cat.Nome, t.Descricao, -ta.DiasRestantes)})
				case ta.DiasRestantes <= 14:
					ta.Situacao = "vence_logo"
					av.VencemLogo++
					pontos += 7
					urgentes = append(urgentes, urgente{ta.DiasRestantes, fmt.Sprintf("%s: %s (vence em %d dias)", cat.Nome, t.Descricao, ta.DiasRestantes)})
				default:
					ta.Situacao = "em_dia"
					pontos += 10
				}
			}
			ca.Tarefas = append(ca.Tarefas, ta)
		}
		ca.Nota = pontos * 10 / len(cat.Tarefas) // 10 pts/tarefa -> 0–100
		somaNotas += ca.Nota
		av.Comodos = append(av.Comodos, ca)
	}
	av.NotaCasa = somaNotas / len(av.Comodos)
	sort.SliceStable(urgentes, func(i, j int) bool { return urgentes[i].dias < urgentes[j].dias })
	for i, u := range urgentes {
		if i >= 5 {
			break
		}
		av.Proximas = append(av.Proximas, u.txt)
	}
	if av.Proximas == nil {
		av.Proximas = []string{}
	}
	for _, s := range entrada.Sintomas {
		d, err := diagnosticar(s)
		if err != nil {
			return Avaliacao{}, err
		}
		av.Diagnosticos = append(av.Diagnosticos, d)
	}
	return av, nil
}

func avaliarJSON(dados []byte) (Avaliacao, error) {
	var e Entrada
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return Avaliacao{}, fmt.Errorf("JSON inválido: %v", err)
	}
	return avaliar(e)
}

// ---- Diagnóstico guiado ----

type Diagnostico struct {
	Sintoma           string   `json:"sintoma"`
	Titulo            string   `json:"titulo"`
	Gravidade         string   `json:"gravidade"` // baixa | media | alta | emergencia
	VocePode          bool     `json:"voce_pode_fazer"`
	Passos            []string `json:"passos"`
	ChameProfissional string   `json:"chame_profissional_quando"`
}

var diagnosticos = map[string]Diagnostico{
	"torneira-pingando": {
		Sintoma: "torneira-pingando", Titulo: "Torneira pingando", Gravidade: "baixa", VocePode: true,
		Passos: []string{
			"Feche o registro do cômodo (ou o geral) e abra a torneira para aliviar a pressão.",
			"Retire o acabamento e desrosqueie o reparo (cartucho ou vedante) com chave apropriada.",
			"Troque a borracha de vedação (carrapeta) ou o reparo completo — leve o velho à loja para casar o modelo.",
			"Monte, abra o registro devagar e confira se o pingo parou e se não vaza pela base.",
		},
		ChameProfissional: "Se o registro não fechar, a rosca estiver espanada ou o vazamento for dentro da parede (mancha crescendo).",
	},
	"ralo-lento": {
		Sintoma: "ralo-lento", Titulo: "Ralo descendo devagar", Gravidade: "baixa", VocePode: true,
		Passos: []string{
			"Retire a grelha e puxe cabelo/resíduos com luva ou pinça.",
			"Despeje água quente (não fervente em PVC) e teste o escoamento.",
			"Persistindo, abra o sifão sobre um balde e limpe por dentro.",
			"Evite soda cáustica: corrói tubulação e queima pele/olhos.",
		},
		ChameProfissional: "Se vários ralos entupirem juntos ou voltar esgoto: pode ser a rede principal — desentupidora.",
	},
	"porta-rangendo": {
		Sintoma: "porta-rangendo", Titulo: "Porta rangendo ou raspando", Gravidade: "baixa", VocePode: true,
		Passos: []string{
			"Rangido: uma gota de óleo lubrificante ou grafite em pó em cada dobradiça, abrindo e fechando para espalhar.",
			"Raspando no chão: confira se os parafusos da dobradiça superior afrouxaram e reaperte.",
			"Madeira inchada na umidade costuma voltar ao normal em dias secos; não lixe no auge do inchaço.",
		},
		ChameProfissional: "Se a porta empenou, o batente soltou da parede ou a fechadura não alinha mais.",
	},
	"mofo-parede": {
		Sintoma: "mofo-parede", Titulo: "Mofo na parede ou no teto", Gravidade: "media", VocePode: true,
		Passos: []string{
			"Ache a fonte de umidade primeiro (infiltração, vapor sem ventilação, móvel encostado) — sem isso o mofo volta.",
			"Área pequena: luva, máscara e pano com água sanitária diluída; ventile bem o cômodo.",
			"Seque, afaste móveis 5 cm da parede e melhore a ventilação diária.",
			"Só repinte com tinta antimofo depois da parede seca e da causa resolvida.",
		},
		ChameProfissional: "Mofo extenso, recorrente ou com mancha de infiltração ativa: pode haver vazamento oculto — encanador/impermeabilização.",
	},
	"descarga-vazando": {
		Sintoma: "descarga-vazando", Titulo: "Descarga vazando ou disparando sozinha", Gravidade: "media", VocePode: true,
		Passos: []string{
			"Feche o registro do vaso e retire a tampa da caixa acoplada.",
			"Confira a boia: se a água passa do nível e escorre pelo ladrão, regule a altura da boia.",
			"Se vaza para o vaso sem parar, a vedação do mecanismo de saída cansou — troque o kit (leve o modelo à loja).",
			"Abra o registro e teste 3 descargas seguidas.",
		},
		ChameProfissional: "Vazamento na base do vaso ou no cano da parede: encanador (a vedação do piso não é reparo de iniciante).",
	},
	"disjuntor-desarmando": {
		Sintoma: "disjuntor-desarmando", Titulo: "Disjuntor desarmando", Gravidade: "alta", VocePode: false,
		Passos: []string{
			"Não fique religando: disjuntor desarmando é proteção funcionando, não defeito.",
			"Desligue os aparelhos do circuito e tente religar uma única vez; se desarmar de novo, pare.",
			"Anote o que estava ligado quando desarmou — essa informação ajuda o eletricista.",
			"Cheiro de queimado, tomada quente ou faísca: desligue o geral e não use o circuito.",
		},
		ChameProfissional: "Sempre: quadro elétrico e fiação são de eletricista habilitado. Nunca troque o disjuntor por um maior — isso remove a proteção e cria risco de incêndio.",
	},
	"cheiro-de-gas": {
		Sintoma: "cheiro-de-gas", Titulo: "Cheiro de gás", Gravidade: "emergencia", VocePode: false,
		Passos: []string{
			"Não acenda luz, não ligue/desligue nada elétrico, não use o celular no local.",
			"Feche o registro do gás se conseguir sem esforço e abra portas e janelas.",
			"Saia do imóvel com todos (inclusive pets) e só então ligue para a distribuidora de gás ou 193 (bombeiros).",
		},
		ChameProfissional: "Imediatamente — emergência. Gás nunca é reparo caseiro.",
	},
	"trinca-parede": {
		Sintoma: "trinca-parede", Titulo: "Trinca na parede", Gravidade: "media", VocePode: false,
		Passos: []string{
			"Fotografe com uma régua ao lado e anote a data; repita em 30 dias para ver se cresce.",
			"Fissura fina e estável (cabelo) costuma ser retração de reboco/tinta.",
			"Trinca diagonal, larga (passa um cartão), em viga/pilar ou com porta emperrando é sinal estrutural.",
		},
		ChameProfissional: "Trinca larga, crescente, diagonal ou em elemento estrutural: engenheiro/arquiteto antes de qualquer massa corrida.",
	},
	"vazamento-cano": {
		Sintoma: "vazamento-cano", Titulo: "Vazamento em cano aparente", Gravidade: "alta", VocePode: false,
		Passos: []string{
			"Feche o registro geral imediatamente — água vazando destrói piso e parede em horas.",
			"Seque o local, coloque balde e fotografe o ponto do vazamento.",
			"Fita veda-rosca ou abraçadeira são curativos de horas, não conserto.",
		},
		ChameProfissional: "Encanador no mesmo dia; se o vazamento for do vizinho de cima, acione o condomínio e registre por escrito.",
	},
}

func sintomasValidos() []string {
	ids := make([]string, 0, len(diagnosticos))
	for id := range diagnosticos {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func diagnosticar(sintoma string) (Diagnostico, error) {
	d, ok := diagnosticos[strings.TrimSpace(sintoma)]
	if !ok {
		return Diagnostico{}, fmt.Errorf("sintoma desconhecido %q (válidos: %s)", sintoma, strings.Join(sintomasValidos(), ", "))
	}
	return d, nil
}
