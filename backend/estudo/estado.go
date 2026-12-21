package estudo

import "database/sql"

// Estado é tudo o que a tela inicial e o painel de conteúdos precisam.
type Estado struct {
	Areas       []AreaEstado   `json:"areas"`
	Topicos     []TopicoEstado `json:"topicos"`
	Resumo      Resumo         `json:"resumo"`
	Amanha      Amanha         `json:"amanha"`
	Sequencia   int            `json:"sequencia"`
	NovosPorDia int            `json:"novos_por_dia"`
	TemTopicos  bool           `json:"tem_topicos"` // algum tópico já tem aula (ativo)
	// FaltamEntrevista: dias até a entrevista da preparação ativa; nil sem preparação.
	FaltamEntrevista *int `json:"faltam_entrevista"`
}

type AreaEstado struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Slot  int    `json:"slot"`
	Icone string `json:"icone"`
}

type TopicoEstado struct {
	ID        int64  `json:"id"`
	AreaID    int64  `json:"area_id"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Nivel     int    `json:"nivel"`
	Status    string `json:"status"`
	Devidos   int    `json:"devidos"`
	Lista     string `json:"lista"` // "estudando", "dominados" ou "oculto" (regras.go)
	// Escolhivel: dá para marcar o tópico na revisão escolhida (ativo e com algum card já estudado).
	Escolhivel bool `json:"escolhivel"`
	// Preparando: a IA está escrevendo a aula e as perguntas agora (quem preenche é a API).
	Preparando bool `json:"preparando,omitempty"`
	Entrevista bool `json:"entrevista"` // faz parte da preparação ativa
}

type Resumo struct {
	Revisar        int `json:"revisar"`
	Novos          int `json:"novos"`
	PerguntasNovas int `json:"perguntas_novas"`
	Revisados      int `json:"revisados"` // cards diferentes já respondidos hoje
	// PodeMais: quantas perguntas novas ainda dá para pedir hoje (uma por tópico elegível).
	// Zero esconde o botão "Mais perguntas novas".
	PodeMais int `json:"pode_mais"`
	Total    int `json:"total"`   // revisar + novos + perguntas novas
	Minutos  int `json:"minutos"` // estimativa de quanto tempo a revisão leva
}

type Amanha struct {
	Revisar int `json:"revisar"`
	Chat    int `json:"chat"` // cards avulsos (do chat ou de um material) que entram amanhã
}

// LerEstado junta áreas, tópicos, o resumo da revisão de hoje e a previsão de amanhã.
func (b *Banco) LerEstado(tx *sql.Tx) (*Estado, error) {
	e := &Estado{Areas: []AreaEstado{}, Topicos: []TopicoEstado{}, NovosPorDia: b.novosPorDia}
	fimHoje := instante(fimDoDia(agora()))
	fimAmanha := instante(fimDoDia(hoje().AddDate(0, 0, 1)))

	linhas, err := tx.Query("SELECT id, nome, slot, icone FROM areas ORDER BY slot")
	if err != nil {
		return nil, err
	}
	for linhas.Next() {
		var a AreaEstado
		if err := linhas.Scan(&a.ID, &a.Nome, &a.Slot, &a.Icone); err != nil {
			linhas.Close()
			return nil, err
		}
		e.Areas = append(e.Areas, a)
	}
	linhas.Close()

	linhas, err = tx.Query(`
		SELECT t.id, t.area_id, t.nome, COALESCE(t.descricao, ''), t.nivel, t.status,
		       (SELECT COUNT(*) FROM cards c WHERE c.topico_id = t.id AND c.novo = 0 AND c.due < ?),
		       `+escolhivel+`, t.id IN (`+topicosDaPreparacao+`)
		FROM topicos t ORDER BY t.id`, fimHoje)
	if err != nil {
		return nil, err
	}
	for linhas.Next() {
		var t TopicoEstado
		if err := linhas.Scan(&t.ID, &t.AreaID, &t.Nome, &t.Descricao, &t.Nivel, &t.Status, &t.Devidos, &t.Escolhivel, &t.Entrevista); err != nil {
			linhas.Close()
			return nil, err
		}
		t.Lista = ListaDoTopico(t.Status, t.Nivel)
		e.TemTopicos = e.TemTopicos || t.Status == "ativo"
		e.Topicos = append(e.Topicos, t)
	}
	linhas.Close()

	sessao, err := b.MontarSessao(tx, 0)
	if err != nil {
		return nil, err
	}
	desafiosPendentes := 0
	for _, c := range sessao {
		switch {
		case !c.Novo:
			e.Resumo.Revisar++
		case c.Origem == "desafio":
			desafiosPendentes++
		default:
			e.Resumo.Novos++
		}
	}
	aGerar, err := TopicosParaDesafio(tx, DesafiosTopicos, false)
	if err != nil {
		return nil, err
	}
	e.Resumo.PerguntasNovas = desafiosPendentes + len(aGerar)*DesafiosPorTopico
	extras, err := TopicosParaDesafio(tx, MaxPerguntasExtras, true)
	if err != nil {
		return nil, err
	}
	e.Resumo.PodeMais = len(extras)
	e.Resumo.Total = e.Resumo.Revisar + e.Resumo.Novos + e.Resumo.PerguntasNovas
	e.Resumo.Minutos = MinutosEstimados(e.Resumo.Total)

	// DISTINCT: um card errado e refeito na mesma sessão conta uma vez só.
	err = tx.QueryRow("SELECT COUNT(DISTINCT card_id) FROM revisoes WHERE dia = ?", dia(hoje())).Scan(&e.Resumo.Revisados)
	if err != nil {
		return nil, err
	}

	err = tx.QueryRow(`
		SELECT COALESCE(SUM(CASE WHEN c.novo = 0 AND c.due >= ? AND c.due < ? THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN c.novo = 1 AND c.origem = 'chat' AND c.due >= ? AND c.due < ? THEN 1 ELSE 0 END), 0)
		FROM cards c JOIN topicos t ON t.id = c.topico_id WHERE t.status = 'ativo'`,
		fimHoje, fimAmanha, fimHoje, fimAmanha).Scan(&e.Amanha.Revisar, &e.Amanha.Chat)
	if err != nil {
		return nil, err
	}

	if e.Sequencia, err = Sequencia(tx); err != nil {
		return nil, err
	}
	p, err := PreparacaoAtiva(tx)
	if p != nil {
		e.FaltamEntrevista = &p.Faltam
	}
	return e, err
}
