package estudo

// Preparação para entrevista: tópicos do caderno treinados até uma data. Os cards são os de
// sempre (FSRS, nível, teoria); o que muda é que os novos vêm em rodadas, fora do limite diário,
// e nenhum intervalo passa da metade dos dias que faltam para a entrevista.

import (
	"cmp"
	"database/sql"
	"errors"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	TamanhoRodada       = 20
	PerguntasPorAssunto = 10 // perguntas de entrevista que cada assunto ganha ao entrar
	MinimoNovasNaFila   = 10 // abaixo disso, a rodada pede mais perguntas à IA
	AcertoFraco         = 60 // % de acerto abaixo do qual o assunto precisa de reforço
	DiasNaAgenda        = 30 // a agenda do painel mostra no máximo este tanto de dias
)

// ErrJaExiste: já há uma preparação ativa (só uma por vez).
var ErrJaExiste = errors.New("já existe")

// topicosDaPreparacao lista os tópicos da preparação ativa, para usar em "IN (...)".
const topicosDaPreparacao = `SELECT pt.topico_id FROM preparacao_topicos pt
	JOIN preparacoes p ON p.id = pt.preparacao_id WHERE p.ativa = 1`

// limitarAteEntrevista encurta o intervalo em dias para no máximo metade dos dias que faltam
// (no mínimo 1): o card ainda volta antes da entrevista. Depois da data, nada muda.
func limitarAteEntrevista(e estadoCard, ref time.Time, entrevista string) estadoCard {
	if entrevista == "" || e.ScheduledDays == 0 {
		return e
	}
	faltam := diasEntre(ref, lerDia(entrevista))
	teto := max(1, faltam/2)
	if faltam <= 0 || int(e.ScheduledDays) <= teto {
		return e
	}
	e.ScheduledDays = uint64(teto)
	e.Due = ref.Add(time.Duration(teto) * 24 * time.Hour)
	return e
}

// DataEntrevistaValida aceita um dia (AAAA-MM-DD) de hoje até um ano para frente.
func DataEntrevistaValida(data string) bool {
	d := lerDia(data)
	return !d.IsZero() && !d.Before(hoje()) && d.Before(hoje().AddDate(1, 0, 0))
}

type Preparacao struct {
	ID             int64  `json:"id"`
	Vaga           string `json:"vaga"`
	DataEntrevista string `json:"data_entrevista"`
	DescricaoVaga  string `json:"descricao_vaga"`
	Faltam         int    `json:"faltam"` // dias até a entrevista: 0 é hoje, negativo já passou
	criadaEm       string
}

// PreparacaoAtiva devolve nil quando não há preparação ativa.
func PreparacaoAtiva(tx *sql.Tx) (*Preparacao, error) {
	var p Preparacao
	err := tx.QueryRow("SELECT id, vaga, data_entrevista, descricao_vaga, criada_em FROM preparacoes WHERE ativa = 1").
		Scan(&p.ID, &p.Vaga, &p.DataEntrevista, &p.DescricaoVaga, &p.criadaEm)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Faltam = diasEntre(agora(), lerDia(p.DataEntrevista))
	return &p, nil
}

// CriarPreparacao devolve ErrJaExiste se já há uma ativa.
func CriarPreparacao(tx *sql.Tx, vaga, dataEntrevista, descricao string) (int64, error) {
	if atual, err := PreparacaoAtiva(tx); err != nil || atual != nil {
		return 0, cmp.Or(err, ErrJaExiste)
	}
	res, err := tx.Exec("INSERT INTO preparacoes (vaga, data_entrevista, descricao_vaga, criada_em) VALUES (?, ?, ?, ?)",
		strings.TrimSpace(vaga), dataEntrevista, strings.TrimSpace(descricao), instante(agora()))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// EditarPreparacao troca vaga, data e descrição da preparação ativa (ErrNaoEncontrado se não há).
// As revisões que cairiam depois da data nova são antecipadas.
func EditarPreparacao(tx *sql.Tx, vaga, dataEntrevista, descricao string) error {
	atual, err := PreparacaoAtiva(tx)
	if err != nil || atual == nil {
		return cmp.Or(err, ErrNaoEncontrado)
	}
	_, err = tx.Exec("UPDATE preparacoes SET vaga = ?, data_entrevista = ?, descricao_vaga = ? WHERE id = ?",
		strings.TrimSpace(vaga), dataEntrevista, strings.TrimSpace(descricao), atual.ID)
	if err != nil {
		return err
	}
	return anteciparRevisoes(tx, atual.ID, dataEntrevista)
}

// IncluirNaPreparacao junta tópicos à preparação (os que já estão nela ficam como estão) e traz
// para antes da entrevista os cards deles que só voltariam depois dela.
func IncluirNaPreparacao(tx *sql.Tx, preparacaoID int64, topicos []int64) error {
	var entrevista string
	if err := tx.QueryRow("SELECT data_entrevista FROM preparacoes WHERE id = ?", preparacaoID).Scan(&entrevista); err != nil {
		return err
	}
	for _, id := range topicos {
		if _, err := tx.Exec("INSERT OR IGNORE INTO preparacao_topicos (preparacao_id, topico_id) VALUES (?, ?)", preparacaoID, id); err != nil {
			return err
		}
	}
	return anteciparRevisoes(tx, preparacaoID, entrevista)
}

// anteciparRevisoes aplica aos cards já revisados da preparação o mesmo teto de
// limitarAteEntrevista, contado de hoje: quem venceria depois do teto passa a vencer nele.
func anteciparRevisoes(tx *sql.Tx, preparacaoID int64, entrevista string) error {
	faltam := diasEntre(agora(), lerDia(entrevista))
	if faltam <= 0 {
		return nil
	}
	teto := instante(agora().Add(time.Duration(max(1, faltam/2)) * 24 * time.Hour))
	_, err := tx.Exec(`UPDATE cards SET due = ?, fsrs = json_set(fsrs, '$.Due', ?)
		WHERE novo = 0 AND due > ? AND topico_id IN (SELECT topico_id FROM preparacao_topicos WHERE preparacao_id = ?)`,
		teto, teto, teto, preparacaoID)
	return err
}

// EncerrarPreparacao desliga a preparação ativa: os cards seguem no caderno, no ritmo normal.
func EncerrarPreparacao(tx *sql.Tx) error {
	_, err := tx.Exec("UPDATE preparacoes SET ativa = 0, encerrada_em = ? WHERE ativa = 1", instante(agora()))
	return err
}

// InserirPerguntas grava perguntas de entrevista no tópico: entram como cards novos (só nas
// rodadas enquanto a preparação estiver ativa) e devolvem os ids.
func InserirPerguntas(tx *sql.Tx, topicoID int64, cards []CardNovo) ([]int64, error) {
	ids := make([]int64, 0, len(cards))
	for _, c := range cards {
		id, err := InserirCard(tx, topicoID, c, "manual", time.Time{})
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec("UPDATE cards SET entrevista = 1 WHERE id = ?", id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// AssuntoPreparacao é um tópico da preparação com o que o painel mostra dele.
type AssuntoPreparacao struct {
	ID        int64  `json:"id"`
	Nome      string `json:"nome"`
	Area      string `json:"area"`
	Slot      int    `json:"slot"`
	Icone     string `json:"icone"`
	Nivel     int    `json:"nivel"`
	Status    string `json:"status"`
	Acerto    *int   `json:"acerto"` // % nas últimas JanelaDesempenho respostas; nil se ainda não treinado
	Perguntas int    `json:"perguntas"`
	Novas     int    `json:"novas"`
	Devidas   int    `json:"devidas"`
	// Preparando: a IA está escrevendo a aula ou perguntas agora (quem preenche é a API).
	Preparando  bool `json:"preparando,omitempty"`
	acertoAntes *int
}

func (a AssuntoPreparacao) fraco() bool { return a.Acerto != nil && *a.Acerto < AcertoFraco }

// AssuntosDaPreparacao lista os tópicos da preparação, com o acerto de agora e o de uma semana atrás.
func AssuntosDaPreparacao(tx *sql.Tx, preparacaoID int64) ([]AssuntoPreparacao, error) {
	linhas, err := tx.Query(`
		SELECT t.id, t.nome, a.nome, a.slot, a.icone, t.nivel, t.status,
		       (SELECT COUNT(*) FROM cards c WHERE c.topico_id = t.id),
		       (SELECT COUNT(*) FROM cards c WHERE c.topico_id = t.id AND c.novo = 1),
		       (SELECT COUNT(*) FROM cards c WHERE c.topico_id = t.id AND c.novo = 0 AND c.due < ?)
		FROM preparacao_topicos pt JOIN topicos t ON t.id = pt.topico_id JOIN areas a ON a.id = t.area_id
		WHERE pt.preparacao_id = ? ORDER BY t.id`, instante(fimDoDia(agora())), preparacaoID)
	if err != nil {
		return nil, err
	}
	assuntos := []AssuntoPreparacao{}
	for linhas.Next() {
		var a AssuntoPreparacao
		if err := linhas.Scan(&a.ID, &a.Nome, &a.Area, &a.Slot, &a.Icone, &a.Nivel, &a.Status, &a.Perguntas, &a.Novas, &a.Devidas); err != nil {
			linhas.Close()
			return nil, err
		}
		assuntos = append(assuntos, a)
	}
	linhas.Close() // fecha antes das próximas consultas: a transação usa uma conexão só
	if err := linhas.Err(); err != nil {
		return nil, err
	}
	semanaPassada := hoje().AddDate(0, 0, -7)
	for i := range assuntos {
		if assuntos[i].Acerto, err = acertoAte(tx, assuntos[i].ID, fimDoDia(agora())); err != nil {
			return nil, err
		}
		if assuntos[i].acertoAntes, err = acertoAte(tx, assuntos[i].ID, semanaPassada); err != nil {
			return nil, err
		}
	}
	return assuntos, nil
}

// acertoAte é o % de acerto (nota >= 3) nas últimas JanelaDesempenho respostas antes de "ate";
// nil sem respostas.
func acertoAte(tx *sql.Tx, topicoID int64, ate time.Time) (*int, error) {
	var taxa sql.NullFloat64
	err := tx.QueryRow(`SELECT AVG(nota >= 3) FROM
		(SELECT nota FROM revisoes WHERE topico_id = ? AND revisado_em < ? ORDER BY id DESC LIMIT ?)`,
		topicoID, instante(ate), JanelaDesempenho).Scan(&taxa)
	if err != nil || !taxa.Valid {
		return nil, err
	}
	p := int(math.Round(taxa.Float64 * 100))
	return &p, nil
}

// prontidao é a média do acerto dos assuntos (assunto não treinado conta zero). antes usa o
// acerto de uma semana atrás; o segundo valor diz se havia alguma resposta naquela época.
func prontidao(assuntos []AssuntoPreparacao, antes bool) (int, bool) {
	if len(assuntos) == 0 {
		return 0, false
	}
	soma, algum := 0, false
	for _, a := range assuntos {
		acerto := a.Acerto
		if antes {
			acerto = a.acertoAntes
		}
		if acerto != nil {
			soma += *acerto
			algum = true
		}
	}
	return int(math.Round(float64(soma) / float64(len(assuntos)))), algum
}

// Composicao diz de onde vêm os cards de uma rodada.
type Composicao struct {
	Vencidas int `json:"vencidas"`
	Novas    int `json:"novas"`
	Reforco  int `json:"reforco"`
	Total    int `json:"total"`
}

// RodadaDaPreparacao monta até TamanhoRodada cards dos assuntos da preparação (só dos fracos,
// com soFracos), alternando revisão e pergunta nova:
//   - as novas vêm em rodízio entre os assuntos, os mais fracos (e os não treinados) primeiro,
//     e ficam com pelo menos metade da rodada quando há revisões de sobra;
//   - as vencidas até hoje, as mais atrasadas primeiro;
//   - se ainda faltar, reforço: cards já vistos dos assuntos fracos que vencem logo.
func RodadaDaPreparacao(tx *sql.Tx, preparacaoID int64, soFracos bool) ([]Card, Composicao, error) {
	assuntos, err := AssuntosDaPreparacao(tx, preparacaoID)
	if err != nil {
		return nil, Composicao{}, err
	}
	var ids, fracos []int64
	for _, a := range assuntos {
		if a.fraco() {
			fracos = append(fracos, a.ID)
		}
		if !soFracos || a.fraco() {
			ids = append(ids, a.ID)
		}
	}
	if len(ids) == 0 {
		return []Card{}, Composicao{}, nil
	}
	marcas, args := marcadores(ids)
	fim := instante(fimDoDia(agora()))

	vencidas, err := consultarCards(tx, selectCard+" WHERE c.novo = 0 AND c.due < ? AND c.topico_id IN ("+marcas+") ORDER BY c.due LIMIT ?",
		append(append([]any{fim}, args...), TamanhoRodada)...)
	if err != nil {
		return nil, Composicao{}, err
	}
	candidatas, err := consultarCards(tx, selectCard+" WHERE c.novo = 1 AND t.status = 'ativo' AND c.topico_id IN ("+marcas+") ORDER BY c.id", args...)
	if err != nil {
		return nil, Composicao{}, err
	}
	novas := rodizio(candidatas, assuntos)
	novas = novas[:min(len(novas), max(TamanhoRodada/2, TamanhoRodada-len(vencidas)))]
	vencidas = vencidas[:min(len(vencidas), TamanhoRodada-len(novas))]

	reforco := []Card{}
	if falta := TamanhoRodada - len(novas) - len(vencidas); falta > 0 {
		origem := ids
		if !soFracos && len(fracos) > 0 {
			origem = fracos
		}
		m, a := marcadores(origem)
		reforco, err = consultarCards(tx, selectCard+" WHERE c.novo = 0 AND c.due >= ? AND c.topico_id IN ("+m+") ORDER BY c.due LIMIT ?",
			append(append([]any{fim}, a...), falta)...)
		if err != nil {
			return nil, Composicao{}, err
		}
	}
	comp := Composicao{Vencidas: len(vencidas), Novas: len(novas), Reforco: len(reforco)}
	comp.Total = comp.Vencidas + comp.Novas + comp.Reforco
	return intercalar(append(vencidas, reforco...), novas, 1), comp, nil
}

// rodizio ordena os cards novos pegando um de cada assunto por vez, do assunto mais fraco para
// o mais forte (os ainda não treinados primeiro).
func rodizio(cards []Card, assuntos []AssuntoPreparacao) []Card {
	ordem := slices.Clone(assuntos)
	slices.SortStableFunc(ordem, func(a, b AssuntoPreparacao) int {
		if (a.Acerto == nil) != (b.Acerto == nil) {
			if a.Acerto == nil {
				return -1
			}
			return 1
		}
		if a.Acerto == nil {
			return 0
		}
		return cmp.Compare(*a.Acerto, *b.Acerto)
	})
	porAssunto := map[int64][]Card{}
	for _, c := range cards {
		porAssunto[c.TopicoID] = append(porAssunto[c.TopicoID], c)
	}
	fila := make([]Card, 0, len(cards))
	for len(fila) < len(cards) {
		for _, a := range ordem {
			if resto := porAssunto[a.ID]; len(resto) > 0 {
				fila = append(fila, resto[0])
				porAssunto[a.ID] = resto[1:]
			}
		}
	}
	return fila
}

// DiaAgenda: quantos cards da preparação vencem num dia.
type DiaAgenda struct {
	Dia   string `json:"dia"`
	Cards int    `json:"cards"`
}

// agendaAteEntrevista conta os cards já vistos que vencem em cada dia, de hoje (com os atrasados)
// até a véspera da entrevista.
func agendaAteEntrevista(tx *sql.Tx, faltam int) ([]DiaAgenda, error) {
	dias := min(faltam, DiasNaAgenda)
	agenda := make([]DiaAgenda, max(dias, 0))
	if dias <= 0 {
		return agenda, nil
	}
	for i := range agenda {
		agenda[i].Dia = dia(hoje().AddDate(0, 0, i))
	}
	linhas, err := tx.Query("SELECT c.due FROM cards c WHERE c.novo = 0 AND c.due < ? AND c.topico_id IN ("+topicosDaPreparacao+")",
		instante(hoje().AddDate(0, 0, dias)))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	for linhas.Next() {
		var due string
		if err := linhas.Scan(&due); err != nil {
			return nil, err
		}
		agenda[max(0, diasEntre(agora(), lerInstante(due)))].Cards++
	}
	return agenda, linhas.Err()
}

// PainelPreparacao é tudo o que a aba Entrevista mostra.
type PainelPreparacao struct {
	Preparacao
	Prontidao int                  `json:"prontidao"`
	Delta     *int                 `json:"delta"` // pontos de prontidão desde a semana passada; nil sem base
	Perguntas int                  `json:"perguntas"`
	Vistas    int                  `json:"vistas"`
	Rodadas   int                  `json:"rodadas"`
	Assuntos  []AssuntoPreparacao  `json:"assuntos"`
	Agenda    []DiaAgenda          `json:"agenda"`
	Rodada    Composicao           `json:"rodada"`
	Fracos    int                  `json:"fracos"`
	Materiais []MaterialPreparacao `json:"materiais"`
	Simulados []ResumoSimulado     `json:"simulados"`
	// SimuladoAberto: um simulado começado e ainda não encerrado (nil se não há).
	SimuladoAberto *Simulado `json:"simulado_aberto"`
}

// LerPainel devolve nil quando não há preparação ativa.
func LerPainel(tx *sql.Tx) (*PainelPreparacao, error) {
	p, err := PreparacaoAtiva(tx)
	if err != nil || p == nil {
		return nil, err
	}
	painel := &PainelPreparacao{Preparacao: *p}
	if painel.Assuntos, err = AssuntosDaPreparacao(tx, p.ID); err != nil {
		return nil, err
	}
	for _, a := range painel.Assuntos {
		painel.Perguntas += a.Perguntas
		painel.Vistas += a.Perguntas - a.Novas
		if a.fraco() {
			painel.Fracos++
		}
	}
	painel.Prontidao, _ = prontidao(painel.Assuntos, false)
	if antes, havia := prontidao(painel.Assuntos, true); havia {
		d := painel.Prontidao - antes
		painel.Delta = &d
	}
	err = tx.QueryRow(`SELECT COUNT(*) FROM sessoes_estudo WHERE tipo = 'preparacao' AND iniciada_em >= ?`, p.criadaEm).Scan(&painel.Rodadas)
	if err != nil {
		return nil, err
	}
	if painel.Agenda, err = agendaAteEntrevista(tx, p.Faltam); err != nil {
		return nil, err
	}
	if _, painel.Rodada, err = RodadaDaPreparacao(tx, p.ID, false); err != nil {
		return nil, err
	}
	if painel.Materiais, err = MateriaisDaPreparacao(tx, p.ID); err != nil {
		return nil, err
	}
	if painel.Simulados, painel.SimuladoAberto, err = SimuladosDaPreparacao(tx, p.ID); err != nil {
		return nil, err
	}
	return painel, nil
}

// MaterialPreparacao é o registro de um material anexado (o arquivo não fica guardado).
type MaterialPreparacao struct {
	ID        int64  `json:"id"`
	Nome      string `json:"nome"`
	Tipo      string `json:"tipo"`
	Modo      string `json:"modo"` // "extrair" (perguntas que já estavam nele) ou "criar"
	Perguntas int    `json:"perguntas"`
	CriadoEm  string `json:"criado_em"`
}

func RegistrarMaterial(tx *sql.Tx, preparacaoID int64, m MaterialPreparacao) error {
	_, err := tx.Exec("INSERT INTO preparacao_materiais (preparacao_id, nome, tipo, modo, perguntas, criado_em) VALUES (?, ?, ?, ?, ?, ?)",
		preparacaoID, m.Nome, m.Tipo, m.Modo, m.Perguntas, instante(agora()))
	return err
}

func MateriaisDaPreparacao(tx *sql.Tx, preparacaoID int64) ([]MaterialPreparacao, error) {
	linhas, err := tx.Query("SELECT id, nome, tipo, modo, perguntas, criado_em FROM preparacao_materiais WHERE preparacao_id = ? ORDER BY id", preparacaoID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []MaterialPreparacao{}
	for linhas.Next() {
		var m MaterialPreparacao
		if err := linhas.Scan(&m.ID, &m.Nome, &m.Tipo, &m.Modo, &m.Perguntas, &m.CriadoEm); err != nil {
			return nil, err
		}
		lista = append(lista, m)
	}
	return lista, linhas.Err()
}
