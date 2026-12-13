package estudo

import (
	"fmt"
	"math"
)

// Regras de negócio que a tela só exibe: o frontend recebe o resultado pronto no JSON.
// (Agendamento em agenda.go, sessão em sessao.go, desempenho em desempenho.go.)
const (
	// NivelMaxTeoria: até este nível dá para consultar a teoria durante a revisão.
	NivelMaxTeoria = 2
	// NivelDominado: a partir deste nível o tópico sai da lista "Estudando" (continua na revisão).
	NivelDominado = 4
	// CardsPorPratica: quantos cards o "Praticar" de um tópico traz de uma vez.
	CardsPorPratica = 15
	// MaxCardsEscolhidos: teto da revisão escolhida pela lateral (escolhida.go).
	MaxCardsEscolhidos = 30
	// SegundosPorCard e MinutosMinimos: estimativa de tempo da revisão do dia.
	SegundosPorCard = 42
	MinutosMinimos  = 2
	// AcertoParaReforcar: abaixo desta taxa de acerto (em %), o desempenho sugere "Reforçar agora".
	AcertoParaReforcar = 60
	// SugeridosNaTrilha: quantos itens novos de uma trilha já vêm marcados.
	SugeridosNaTrilha = 3
	// MinutosPorCard: quantos minutos "vale" cada card da fila (veja CardsAteVoltar).
	MinutosPorCard = 1
	// MaxOpcoes: alternativas de uma múltipla escolha (A a D na tela).
	MaxOpcoes = 4
)

// TeoriaLiberada diz se a teoria pode ser consultada durante a revisão de um card.
func TeoriaLiberada(nivelDoTopico int) bool { return nivelDoTopico <= NivelMaxTeoria }

// AvisoTeoriaFechada é o texto mostrado quando a teoria está fechada.
var AvisoTeoriaFechada = fmt.Sprintf("A partir do nível %d, a teoria fica fechada durante a revisão: "+
	"a resposta tem que sair da memória. Fora da revisão, a aula continua na página do tópico.", NivelMaxTeoria+1)

// ListaDoTopico diz em que lista da barra lateral o tópico aparece:
// "estudando", "dominados" ou "oculto" (pausado: não aparece).
func ListaDoTopico(status string, nivel int) string {
	switch {
	case status == "pausado":
		return "oculto"
	case status == "ativo" && nivel >= NivelDominado:
		return "dominados"
	default:
		return "estudando" // ativos e os que vieram de uma trilha ("fila")
	}
}

// MinutosEstimados estima quanto tempo leva revisar "cards" cards.
func MinutosEstimados(cards int) int {
	return max(MinutosMinimos, int(math.Round(float64(cards*SegundosPorCard)/60)))
}

// PrecisaReforco: o tópico vai mal (acerto baixo ou nível caindo) e merece "Reforçar agora".
func PrecisaReforco(acerto *int, tendencia string) bool {
	return tendencia == "desce" || (acerto != nil && *acerto < AcertoParaReforcar)
}

// CardsAteVoltar converte "volta em N minutos" em "volta depois de N cards" na fila da sessão.
// 0 minutos = não volta nesta sessão.
func CardsAteVoltar(minutos int) int {
	if minutos <= 0 {
		return 0
	}
	return max(1, minutos/MinutosPorCard)
}

// RegraDeNivel explica, em uma frase, como o nível de um tópico muda (usa as constantes de agenda.go).
var RegraDeNivel = fmt.Sprintf("Sobe quando você acerta %d de %d perguntas do nível atual e desce quando erra %d de %d. "+
	"As próximas perguntas seguem o nível.", AcertosParaSubir, JanelaNivel, ErrosParaDescer, JanelaNivel)

// MotivoDescida explica, no fim da sessão, por que um tópico desceu de nível.
var MotivoDescida = fmt.Sprintf("Você errou %d das últimas %d; as próximas perguntas ficam mais simples.", ErrosParaDescer, JanelaNivel)

// Conferencia é o resultado de conferir a resposta de um card antes de dar a nota.
// Certa e Correta ficam null quando não se aplicam (ex.: "não sei").
type Conferencia struct {
	Certa        *bool `json:"certa"`
	Correta      *int  `json:"correta"`       // índice da alternativa certa (múltipla escolha)
	NotaSugerida int   `json:"nota_sugerida"` // 0 = nenhuma sugestão
}

// Conferir confere uma múltipla escolha (acertou = Bom, errou = Errei) ou o "não sei" (Errei).
// Resposta escrita é corrigida pela IA, em outra rota.
func Conferir(c *Card, escolha *int, naoSei bool) (*Conferencia, error) {
	if naoSei {
		return &Conferencia{NotaSugerida: 1}, nil
	}
	if c.Tipo != "multipla" || escolha == nil {
		return nil, ErrInvalido
	}
	if *escolha < 0 || *escolha >= len(c.Opcoes) {
		return nil, ErrInvalido
	}
	certa := *escolha == c.Correta
	nota := 1
	if certa {
		nota = 3
	}
	correta := c.Correta
	return &Conferencia{Certa: &certa, Correta: &correta, NotaSugerida: nota}, nil
}
