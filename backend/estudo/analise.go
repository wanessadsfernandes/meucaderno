package estudo

// Análise da preparação: ao encerrar, os números do fim (prontidão, assuntos, rodadas e simulados)
// e a síntese da IA ficam guardados na preparação, para reabrir depois sem mudar com o caderno.

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
)

// SinteseAnalise é o que a IA escreve sobre a preparação inteira.
type SinteseAnalise struct {
	Resumo   string        `json:"resumo"`
	Fortes   []string      `json:"fortes"`
	Melhorar []string      `json:"melhorar"`
	Seguir   []PassoSeguir `json:"seguir"`
}

// PassoSeguir é o que continuar estudando num assunto depois da preparação.
type PassoSeguir struct {
	Assunto string `json:"assunto"`
	OQue    string `json:"o_que"`
}

type AssuntoAnalise struct {
	Nome      string `json:"nome"`
	Area      string `json:"area"`
	Slot      int    `json:"slot"`
	Perguntas int    `json:"perguntas"`
	Acerto    *int   `json:"acerto"` // nil se nunca foi treinado
}

type SimuladoAnalise struct {
	IniciadoEm string `json:"iniciado_em"`
	Respostas  int    `json:"respostas"`
	Boas       int    `json:"boas"`
}

type AnalisePreparacao struct {
	Vaga           string            `json:"vaga"`
	Empresa        string            `json:"empresa"`
	DataEntrevista string            `json:"data_entrevista"`
	EncerradaEm    string            `json:"encerrada_em"`
	Dias           int               `json:"dias"` // de preparação, contando o primeiro e o último
	Prontidao      int               `json:"prontidao"`
	Rodadas        int               `json:"rodadas"`
	Respostas      int               `json:"respostas"` // revisões dos assuntos durante a preparação
	Assuntos       []AssuntoAnalise  `json:"assuntos"`
	Simulados      []SimuladoAnalise `json:"simulados"` // do primeiro ao último
	Sintese        SinteseAnalise    `json:"sintese"`
}

// FotoDaPreparacao tira os números da preparação ativa (ErrNaoEncontrado se não há) e devolve
// também o feedback dos simulados encerrados, do primeiro ao último, para a IA ler.
func FotoDaPreparacao(tx *sql.Tx) (*AnalisePreparacao, []FeedbackSimulado, error) {
	painel, err := LerPainel(tx)
	if err != nil || painel == nil {
		return nil, nil, cmp.Or(err, ErrNaoEncontrado)
	}
	a := &AnalisePreparacao{Vaga: painel.Vaga, Empresa: painel.Empresa, DataEntrevista: painel.DataEntrevista,
		Prontidao: painel.Prontidao, Rodadas: painel.Rodadas, Assuntos: []AssuntoAnalise{}, Simulados: []SimuladoAnalise{}}
	for _, as := range painel.Assuntos {
		a.Assuntos = append(a.Assuntos, AssuntoAnalise{Nome: as.Nome, Area: as.Area, Slot: as.Slot, Perguntas: as.Perguntas, Acerto: as.Acerto})
	}
	var criada string
	if err := tx.QueryRow("SELECT criada_em FROM preparacoes WHERE id = ?", painel.ID).Scan(&criada); err != nil {
		return nil, nil, err
	}
	a.Dias = diasEntre(lerInstante(criada), agora()) + 1
	err = tx.QueryRow(`SELECT COUNT(*) FROM revisoes WHERE revisado_em >= ?
		AND topico_id IN (SELECT topico_id FROM preparacao_topicos WHERE preparacao_id = ?)`, criada, painel.ID).Scan(&a.Respostas)
	if err != nil {
		return nil, nil, err
	}

	linhas, err := tx.Query(selectSimulado+" WHERE preparacao_id = ? AND feedback IS NOT NULL ORDER BY id", painel.ID)
	if err != nil {
		return nil, nil, err
	}
	defer linhas.Close()
	feedbacks := []FeedbackSimulado{}
	for linhas.Next() {
		s, err := lerSimulado(linhas)
		if err != nil {
			return nil, nil, err
		}
		if s.Feedback == nil {
			continue
		}
		a.Simulados = append(a.Simulados, SimuladoAnalise{IniciadoEm: s.IniciadoEm, Respostas: len(s.Feedback.Itens), Boas: s.Feedback.Boas})
		feedbacks = append(feedbacks, *s.Feedback)
	}
	return a, feedbacks, linhas.Err()
}

// EncerrarPreparacao desliga a preparação (que precisa estar ativa: senão, ErrNaoEncontrado) e
// guarda a análise. Os cards seguem no caderno, no ritmo normal.
func EncerrarPreparacao(tx *sql.Tx, id int64, a *AnalisePreparacao) error {
	fim := instante(agora())
	a.EncerradaEm = fim
	texto, _ := json.Marshal(a)
	res, err := tx.Exec("UPDATE preparacoes SET ativa = 0, encerrada_em = ?, analise = ? WHERE id = ? AND ativa = 1", fim, string(texto), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// PreparacaoAnterior é uma linha da lista de preparações encerradas.
type PreparacaoAnterior struct {
	ID             int64  `json:"id"`
	Vaga           string `json:"vaga"`
	Empresa        string `json:"empresa"`
	DataEntrevista string `json:"data_entrevista"`
	Prontidao      *int   `json:"prontidao"` // nil: encerrada antes de haver análise
}

// PreparacoesAnteriores lista as encerradas, a mais recente primeiro.
func PreparacoesAnteriores(tx *sql.Tx) ([]PreparacaoAnterior, error) {
	linhas, err := tx.Query(`SELECT id, vaga, empresa, data_entrevista, json_extract(NULLIF(analise, ''), '$.prontidao')
		FROM preparacoes WHERE ativa = 0 ORDER BY encerrada_em DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []PreparacaoAnterior{}
	for linhas.Next() {
		var p PreparacaoAnterior
		var prontidao sql.NullInt64
		if err := linhas.Scan(&p.ID, &p.Vaga, &p.Empresa, &p.DataEntrevista, &prontidao); err != nil {
			return nil, err
		}
		if prontidao.Valid {
			n := int(prontidao.Int64)
			p.Prontidao = &n
		}
		lista = append(lista, p)
	}
	return lista, linhas.Err()
}

// ObterAnalise devolve a análise de uma preparação encerrada (ErrNaoEncontrado se não há).
func ObterAnalise(tx *sql.Tx, id int64) (*AnalisePreparacao, error) {
	var texto string
	err := tx.QueryRow("SELECT analise FROM preparacoes WHERE id = ? AND ativa = 0 AND analise <> ''", id).Scan(&texto)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNaoEncontrado
	}
	if err != nil {
		return nil, err
	}
	var a AnalisePreparacao
	if err := json.Unmarshal([]byte(texto), &a); err != nil {
		return nil, err
	}
	return &a, nil
}
