package estudo

import (
	"encoding/json"
	"math"
	"strconv"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v3"
)

// Regra de nível por tópico: olha as últimas JanelaNivel respostas do nível atual.
const (
	JanelaNivel      = 5
	AcertosParaSubir = 4
	ErrosParaDescer  = 3
)

// Perguntas novas geradas pela IA na revisão. A cota é por dia (outra sessão no mesmo dia não
// gera mais), e só ganha pergunta o tópico ainda não praticado hoje.
const (
	DesafiosTopicos    = 4 // quantos tópicos ganham pergunta nova por dia (automático)
	DesafiosPorTopico  = 1
	MaxPerguntasExtras = 10 // teto do botão "Mais perguntas novas"
	JanelaDesempenho   = 10 // quantas respostas recentes do tópico medem o desempenho
)

// intervaloDesafio diz de quantos em quantos dias o tópico ganha uma pergunta nova, conforme a
// taxa de acerto recente: quem erra mais recebe perguntas novas com mais frequência.
func intervaloDesafio(taxaAcerto float64) int {
	switch {
	case taxaAcerto < 0.6:
		return 1
	case taxaAcerto < 0.85:
		return 3
	default:
		return 7
	}
}

// Como um card volta:
//
//  1. Aprendizagem (card novo, ou antigo que você errou): volta na mesma sessão, em minutos,
//     com passos mais curtos quanto mais você errou o card hoje:
//     - Errei: 1 min (card antigo: 5 min);
//     - Difícil: metade do passo do Bom;
//     - Bom: 10 min sem erros hoje, 5 min com 1 erro, 3 min com 2 ou mais;
//     - vai para dias no 2º Bom seguido (card antigo: no 1º) ou no Fácil.
//     A LimiteRespostasDia-ésima resposta do dia manda o card para dias de qualquer jeito.
//
//  2. Revisão (em dias): o intervalo é do FSRS.
//
// Com a teoria aberta antes de responder, o card volta antes: o intervalo (de minutos ou de dias)
// vira FatorTeoria do normal.
const (
	LimiteRespostasDia = 4 // respostas de um mesmo card por dia
	PassoErroNovo      = 1 // minutos até um card novo errado voltar
	PassoErroAntigo    = 5 // minutos até um card antigo (já em dias) errado voltar
	FatorTeoria        = 0.75
)

// encurtar aplica FatorTeoria a um intervalo, sem ficar abaixo de 1 (minuto ou dia).
func encurtar(n int) int { return max(1, int(math.Round(float64(n)*FatorTeoria))) }

// passoBom diz em quantos minutos o card volta depois de um "Bom" na fase de aprendizagem.
func passoBom(errosHoje int) int {
	switch errosHoje {
	case 0:
		return 10
	case 1:
		return 5
	default:
		return 3
	}
}

// curto atualiza a memória do card na fase de minutos; longo calcula o intervalo em dias (≥ 1).
// Sem fuzz (padrão), então a previsão do botão é exatamente o que acontece.
var (
	curto = fsrs.NewFSRS(parametrosFSRS(true))
	longo = fsrs.NewFSRS(parametrosFSRS(false))
)

func parametrosFSRS(curtoPrazo bool) fsrs.Parameters {
	p := fsrs.DefaultParam()
	p.EnableShortTerm = curtoPrazo
	return p
}

// estadoCard é o JSON da coluna "fsrs": o card do FSRS mais as contas do dia. O fsrs.Card
// embutido mantém compatível o JSON antigo, que era só o fsrs.Card.
type estadoCard struct {
	fsrs.Card
	Hoje contasDoDia
}

// contasDoDia são as respostas do card no dia "Dia"; zera num dia novo.
type contasDoDia struct {
	Dia       string `json:",omitempty"`
	Respostas int    `json:",omitempty"`
	Erros     int    `json:",omitempty"`
	Bons      int    `json:",omitempty"` // "Bom" seguidos desde o último erro
}

// estadoFSRSNovo cria o estado de um card que nunca foi revisado, vencendo em "due".
func estadoFSRSNovo(due time.Time) string {
	c := fsrs.NewCard()
	c.Due = due
	return gravarEstado(estadoCard{Card: c})
}

func gravarEstado(e estadoCard) string {
	b, _ := json.Marshal(e) // não falha: só campos simples
	return string(b)
}

// lerEstadoFSRS ignora campos desconhecidos (ex.: "Confirmar", de versões antigas) e trata JSON
// inválido como card novo.
func lerEstadoFSRS(texto string) estadoCard {
	var e estadoCard
	if err := json.Unmarshal([]byte(texto), &e); err != nil {
		return estadoCard{Card: fsrs.NewCard()}
	}
	return e
}

// emAprendizagem diz se o card está na fase de minutos (o contador da sessão o mostra em vermelho).
func (e estadoCard) emAprendizagem() bool {
	return e.State == fsrs.Learning || e.State == fsrs.Relearning
}

// minutosDoPasso aplica a regra da fase de aprendizagem (descrita junto de LimiteRespostasDia).
// Devolve 0 quando o card vai para dias.
func minutosDoPasso(estado fsrs.State, nota int, hoje contasDoDia) int {
	if nota == 4 || hoje.Respostas >= LimiteRespostasDia {
		return 0
	}
	antigo := estado == fsrs.Review || estado == fsrs.Relearning
	switch nota {
	case 1:
		if antigo {
			return PassoErroAntigo
		}
		return PassoErroNovo
	case 2:
		if estado == fsrs.Review {
			return 0 // card em dias que você lembrou com esforço: continua em dias
		}
		return (passoBom(hoje.Erros) + 1) / 2 // metade, arredondada para cima
	default: // 3, Bom
		if estado == fsrs.Review {
			return 0
		}
		precisa := 2
		if estado == fsrs.Relearning {
			precisa = 1
		}
		if hoje.Bons >= precisa {
			return 0
		}
		return passoBom(hoje.Erros)
	}
}

// agendar aplica uma nota (1 Errei, 2 Difícil, 3 Bom, 4 Fácil) e devolve o estado novo e em
// quantos minutos o card volta nesta sessão (0 = vai para outro dia). teoria: a teoria foi aberta
// antes de responder.
func agendar(atual estadoCard, nota int, ref time.Time, teoria bool) (estadoCard, int) {
	hoje := atual.Hoje
	if hoje.Dia != dia(ref) {
		hoje = contasDoDia{Dia: dia(ref)}
	}
	hoje.Respostas++
	switch nota {
	case 1:
		hoje.Erros++
		hoje.Bons = 0
	case 3:
		hoje.Bons++
	}

	minutos := minutosDoPasso(atual.State, nota, hoje)
	if minutos == 0 {
		novo := longo.Next(atual.Card, ref, fsrs.Rating(nota)).Card
		if teoria {
			novo.ScheduledDays = uint64(encurtar(int(novo.ScheduledDays)))
			novo.Due = ref.Add(time.Duration(novo.ScheduledDays) * 24 * time.Hour)
		}
		return estadoCard{Card: novo, Hoje: hoje}, 0
	}
	if teoria {
		minutos = encurtar(minutos)
	}
	// Fase de minutos: o FSRS curto atualiza a memória do card; o horário de volta é o da nossa regra.
	novo := curto.Next(atual.Card, ref, fsrs.Rating(nota)).Card
	novo.State = fsrs.Learning
	if atual.State == fsrs.Review || atual.State == fsrs.Relearning {
		novo.State = fsrs.Relearning
	}
	novo.Due = ref.Add(time.Duration(minutos) * time.Minute)
	novo.ScheduledDays = 0
	return estadoCard{Card: novo, Hoje: hoje}, minutos
}

// primeiraRespostaDoDia diz se o card ainda não foi respondido no dia de ref.
func primeiraRespostaDoDia(estado string, ref time.Time) bool {
	h := lerEstadoFSRS(estado).Hoje
	return h.Dia != dia(ref) || h.Respostas == 0
}

// revisarFSRS aplica a nota e devolve o novo estado (para gravar), o vencimento e os minutos
// até o card voltar nesta sessão (0 = não volta hoje). entrevista é o dia da entrevista quando
// o tópico está numa preparação ativa ("" se não está).
func revisarFSRS(estado string, nota int, ref time.Time, teoria bool, entrevista string) (string, time.Time, int) {
	novo, minutos := agendar(lerEstadoFSRS(estado), nota, ref, teoria)
	novo = limitarAteEntrevista(novo, ref, entrevista)
	return gravarEstado(novo), novo.Due, minutos
}

// previsoes devolve o texto do próximo intervalo de cada nota ("1".."4") para os botões,
// usando o mesmo agendar da avaliação.
func previsoes(estado string, ref time.Time, teoria bool, entrevista string) map[string]string {
	atual := lerEstadoFSRS(estado)
	textos := make(map[string]string, 4)
	for nota := 1; nota <= 4; nota++ {
		novo, _ := agendar(atual, nota, ref, teoria)
		novo = limitarAteEntrevista(novo, ref, entrevista)
		textos[strconv.Itoa(nota)] = intervaloTexto(novo.Due, ref)
	}
	return textos
}

// atualizarNivel aplica a regra de nível e devolve a nova janela e o novo nível. Só contam
// cards do nível atual ou acima; a janela recomeça a cada mudança de nível.
func atualizarNivel(janela []bool, nivel, nivelCard int, acertou bool) ([]bool, int) {
	if nivelCard < nivel {
		return janela, nivel
	}
	janela = append(janela, acertou)
	if len(janela) > JanelaNivel {
		janela = janela[len(janela)-JanelaNivel:]
	}
	acertos := 0
	for _, a := range janela {
		if a {
			acertos++
		}
	}
	erros := len(janela) - acertos
	switch {
	case acertos >= AcertosParaSubir && nivel < 5:
		return []bool{}, nivel + 1
	case erros >= ErrosParaDescer && nivel > 1:
		return []bool{}, nivel - 1
	}
	return janela, nivel
}
