package estudo

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"slices"
	"time"
)

// MontarSessao monta a fila de cards de hoje. Com topicoID != 0, monta a prática de um tópico só.
//
// A revisão do dia junta, de tópicos ativos:
//   - cards já estudados que vencem até o fim de hoje;
//   - cards novos das aulas, até o limite diário (NovosPorDia menos os já mostrados hoje);
//   - cards do chat/material que vencem hoje e as perguntas novas (desafios) não respondidas.
//
// Os novos são intercalados com as revisões. Os cards novos dos assuntos da preparação ativa
// ficam para as rodadas da preparação e não gastam o limite diário.
func (b *Banco) MontarSessao(tx *sql.Tx, topicoID int64) ([]Card, error) {
	if topicoID != 0 {
		return consultarCards(tx, selectCard+" WHERE c.topico_id = ? ORDER BY c.novo, c.due LIMIT ?", topicoID, CardsPorPratica)
	}

	fim := instante(fimDoDia(agora()))
	const ativo = " AND t.status = 'ativo'"
	const foraDaPreparacao = " AND c.topico_id NOT IN (" + topicosDaPreparacao + ")"
	devidos, err := consultarCards(tx, selectCard+" WHERE c.novo = 0 AND c.due < ?"+ativo+" ORDER BY c.due", fim)
	if err != nil {
		return nil, err
	}

	var apresentadosHoje int
	err = tx.QueryRow("SELECT COUNT(*) FROM cards WHERE apresentado_em = ? AND origem IN ('aula', 'manual')"+
		" AND topico_id NOT IN ("+topicosDaPreparacao+")", dia(hoje())).Scan(&apresentadosHoje)
	if err != nil {
		return nil, err
	}
	restante := max(0, b.novosPorDia-apresentadosHoje)
	novos, err := consultarCards(tx, selectCard+" WHERE c.novo = 1 AND c.origem IN ('aula', 'manual')"+ativo+foraDaPreparacao+" ORDER BY c.id LIMIT ?", restante)
	if err != nil {
		return nil, err
	}

	extras, err := consultarCards(tx, selectCard+
		" WHERE c.novo = 1 AND ((c.origem = 'chat' AND c.due < ?) OR c.origem = 'desafio')"+ativo+foraDaPreparacao+" ORDER BY c.id", fim)
	if err != nil {
		return nil, err
	}
	return intercalar(devidos, append(novos, extras...), 3), nil
}

// intercalar coloca um card novo a cada "cada" revisões; os que sobrarem vão no fim.
func intercalar(devidos, novos []Card, cada int) []Card {
	fila := make([]Card, 0, len(devidos)+len(novos))
	for i, c := range devidos {
		fila = append(fila, c)
		if (i+1)%cada == 0 && len(novos) > 0 {
			fila = append(fila, novos[0])
			novos = novos[1:]
		}
	}
	return append(fila, novos...)
}

// TopicoDesafio é um tópico que vai ganhar perguntas novas hoje.
type TopicoDesafio struct {
	ID         int64
	Nome       string
	Nivel      int
	Area       string
	Existentes []string
}

// TopicosParaDesafio escolhe os tópicos que ganham uma pergunta nova agora, os de menor taxa de
// acerto primeiro. Só entra tópico ativo já estudado, sem resposta hoje, sem card novo esperando
// e sem pergunta nova gerada hoje.
//
// Sem pedidoExtra (revisão automática), valem também a agenda por desempenho (intervaloDesafio)
// e a cota do dia (DesafiosTopicos). Com pedidoExtra, as duas são ignoradas.
func TopicosParaDesafio(tx *sql.Tx, limite int, pedidoExtra bool) ([]TopicoDesafio, error) {
	hojeTxt := dia(hoje())
	if !pedidoExtra {
		var feitosHoje int
		if err := tx.QueryRow("SELECT COUNT(*) FROM topicos WHERE ultimo_desafio = ?", hojeTxt).Scan(&feitosHoje); err != nil {
			return nil, err
		}
		limite = min(limite, DesafiosTopicos-feitosHoje)
	}
	if limite <= 0 {
		return []TopicoDesafio{}, nil
	}

	linhas, err := tx.Query(`
		SELECT t.id, t.nome, t.nivel, a.nome, COALESCE(t.ultimo_desafio, '')
		FROM topicos t JOIN areas a ON a.id = t.area_id
		WHERE t.status = 'ativo'
		  AND EXISTS (SELECT 1 FROM revisoes r WHERE r.topico_id = t.id)
		  AND NOT EXISTS (SELECT 1 FROM revisoes r WHERE r.topico_id = t.id AND r.dia = ?)
		  AND NOT EXISTS (SELECT 1 FROM cards c WHERE c.topico_id = t.id AND c.novo = 1)
		  AND (t.ultimo_desafio IS NULL OR t.ultimo_desafio <> ?)`,
		hojeTxt, hojeTxt)
	if err != nil {
		return nil, err
	}
	type candidato struct {
		TopicoDesafio
		ultimo string
		taxa   float64
	}
	var candidatos []candidato
	for linhas.Next() {
		var c candidato
		if err := linhas.Scan(&c.ID, &c.Nome, &c.Nivel, &c.Area, &c.ultimo); err != nil {
			linhas.Close()
			return nil, err
		}
		candidatos = append(candidatos, c)
	}
	linhas.Close() // fecha antes das próximas consultas: a transação usa uma conexão só
	if err := linhas.Err(); err != nil {
		return nil, err
	}

	var escolhidos []candidato
	for _, c := range candidatos {
		if c.taxa, err = taxaDeAcerto(tx, c.ID); err != nil {
			return nil, err
		}
		if !pedidoExtra && c.ultimo != "" {
			proximo := lerDia(c.ultimo).AddDate(0, 0, intervaloDesafio(c.taxa))
			if proximo.After(hoje()) {
				continue
			}
		}
		escolhidos = append(escolhidos, c)
	}
	// Mais fraco primeiro; empate: o que está há mais tempo sem pergunta nova ("" vem antes).
	slices.SortStableFunc(escolhidos, func(a, b candidato) int {
		if a.taxa != b.taxa {
			return cmp.Compare(a.taxa, b.taxa)
		}
		return cmp.Compare(a.ultimo, b.ultimo)
	})

	lista := []TopicoDesafio{}
	for _, c := range escolhidos[:min(limite, len(escolhidos))] {
		lista = append(lista, c.TopicoDesafio)
	}
	return lista, nil
}

// taxaDeAcerto é a fração de acertos (nota >= 3) nas últimas JanelaDesempenho respostas do tópico.
func taxaDeAcerto(tx *sql.Tx, topicoID int64) (float64, error) {
	var taxa sql.NullFloat64 // NULL quando não há respostas
	err := tx.QueryRow(`SELECT AVG(nota >= 3) FROM
		(SELECT nota FROM revisoes WHERE topico_id = ? ORDER BY id DESC LIMIT ?)`, topicoID, JanelaDesempenho).Scan(&taxa)
	return taxa.Float64, err
}

// MarcarDesafio registra que o tópico ganhou perguntas novas hoje.
func MarcarDesafio(tx *sql.Tx, topicoID int64) error {
	_, err := tx.Exec("UPDATE topicos SET ultimo_desafio = ? WHERE id = ?", dia(hoje()), topicoID)
	return err
}

// Mudanca descreve um tópico que subiu ou desceu de nível.
type Mudanca struct {
	TopicoID int64  `json:"topico_id"`
	Topico   string `json:"topico"`
	Area     string `json:"area"`
	Slot     int    `json:"slot"`
	De       int    `json:"de"`
	Para     int    `json:"para"`
	// TeoriaLiberada vale para o nível novo: a tela atualiza os cards do tópico que já estão na fila.
	TeoriaLiberada bool `json:"teoria_liberada"`
	// Motivo explica uma descida de nível ("" quando sobe).
	Motivo string `json:"motivo"`
}

// ResultadoAvaliacao volta para o frontend depois de cada nota. Mudanca é null se o nível não mudou.
type ResultadoAvaliacao struct {
	Card    *Card    `json:"card"`
	Mudanca *Mudanca `json:"mudanca"`
	// VoltaEm: minutos até o card voltar nesta sessão (0 = vai para outro dia).
	VoltaEm int `json:"volta_em"`
	// VoltaApos: quantos cards da fila passam antes de este card voltar (0 = não volta hoje).
	VoltaApos int `json:"volta_apos"`
	// Sequencia: dias seguidos já contando esta resposta (o selo sobe no primeiro card do dia).
	Sequencia int `json:"sequencia"`
}

// TiposDeSessao são as revisões que a pessoa abre: a do dia, a prática de um tópico, a escolhida
// pela lateral, a de perguntas extras e a rodada da preparação para entrevista. O simulado de
// entrevista também grava uma sessão (tipo "simulado"), mas quem cria é o próprio simulado.
var TiposDeSessao = []string{"dia", "topico", "escolhida", "extras", "preparacao"}

// Sessao é a revisão aberta a que a resposta pertence. O id (um UUID) vem do frontend, e a sessão
// é gravada na primeira resposta: revisão aberta e largada sem resposta não vira sessão.
type Sessao struct {
	ID   string `json:"id"`
	Tipo string `json:"tipo"`
}

func (s *Sessao) valida() bool {
	return s == nil || (s.ID != "" && len(s.ID) <= 64 && slices.Contains(TiposDeSessao, s.Tipo))
}

// TempoMaximoMs: acima disso a pessoa saiu de perto, e o tempo não diz nada (fica nulo).
const TempoMaximoMs = 30 * 60 * 1000

// Resposta é o que chega com a nota.
type Resposta struct {
	Nota    int
	Texto   *string // nil quando não há texto (cards de virar)
	Sessao  *Sessao // nil: fora de uma sessão
	TempoMs int     // da pergunta na tela até responder (virar, escolher ou enviar); 0: não medido
	Teoria  bool    // a teoria do card apareceu na tela antes de responder
}

// Avaliar aplica a nota ao card (FSRS), grava a revisão e atualiza o nível do tópico.
// Com a teoria consultada, o card volta antes (FatorTeoria) e a resposta não mexe no nível.
// Devolve ErrInvalido se a sessão veio sem id ou com tipo desconhecido.
func Avaliar(tx *sql.Tx, cardID int64, r Resposta) (*ResultadoAvaliacao, error) {
	if !r.Sessao.valida() {
		return nil, ErrInvalido
	}
	card, err := ObterCard(tx, cardID)
	if err != nil {
		return nil, err
	}
	nota := r.Nota
	ref := agora()
	var sessao, tempo any // nulos quando não vieram
	if r.Sessao != nil {
		_, err := tx.Exec("INSERT OR IGNORE INTO sessoes_estudo (id, tipo, iniciada_em) VALUES (?, ?, ?)",
			r.Sessao.ID, r.Sessao.Tipo, instante(ref))
		if err != nil {
			return nil, err
		}
		sessao = r.Sessao.ID
	}
	if r.TempoMs > 0 && r.TempoMs <= TempoMaximoMs {
		tempo = r.TempoMs
	}
	teoria := r.Teoria && card.TeoriaLiberada // com a teoria fechada no nível, não houve consulta
	primeiraDoDia := primeiraRespostaDoDia(card.estadoFSRS, ref)
	novoEstado, due, voltaEm := revisarFSRS(card.estadoFSRS, nota, ref, teoria, card.entrevistaEm)
	hojeTxt := dia(hoje())

	_, err = tx.Exec(`UPDATE cards SET fsrs = ?, due = ?, novo = 0, apresentado_em = COALESCE(apresentado_em, ?), ordem = ?
		WHERE id = ?`, novoEstado, instante(due), hojeTxt, card.proximaOrdem(), cardID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(`INSERT INTO revisoes
		(card_id, topico_id, nota, nivel, resposta_usuario, revisado_em, dia, sessao_id, tempo_resposta_ms, teoria_consultada)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cardID, card.TopicoID, nota, card.Nivel, r.Texto, instante(ref), hojeTxt, sessao, tempo, teoria)
	if err != nil {
		return nil, err
	}

	// Só a primeira resposta do card no dia conta para o nível (repetições da aprendizagem não), e
	// só se veio da memória: com a teoria consultada ela fica neutra.
	var mudanca *Mudanca
	if primeiraDoDia && !teoria {
		de, para, err := atualizarNivelDoTopico(tx, card.TopicoID, card.Nivel, nota >= 3, hojeTxt)
		if err != nil {
			return nil, err
		}
		if para != de {
			mudanca = &Mudanca{TopicoID: card.TopicoID, Topico: card.Topico, Area: card.Area, Slot: card.Slot,
				De: de, Para: para, TeoriaLiberada: TeoriaLiberada(para)}
			if para < de {
				mudanca.Motivo = MotivoDescida
			}
		}
	}

	atualizado, err := ObterCard(tx, cardID)
	if err != nil {
		return nil, err
	}
	sequencia, err := Sequencia(tx)
	if err != nil {
		return nil, err
	}
	return &ResultadoAvaliacao{Card: atualizado, Mudanca: mudanca, VoltaEm: voltaEm, VoltaApos: CardsAteVoltar(voltaEm),
		Sequencia: sequencia}, nil
}

// atualizarNivelDoTopico registra o acerto/erro de uma pergunta de nível nivelPergunta na janela do
// tópico e devolve o nível de antes e o de agora (iguais quando não mudou).
func atualizarNivelDoTopico(tx *sql.Tx, topicoID int64, nivelPergunta int, acertou bool, hojeTxt string) (int, int, error) {
	var antes int
	var janelaJSON string
	if err := tx.QueryRow("SELECT nivel, janela FROM topicos WHERE id = ?", topicoID).Scan(&antes, &janelaJSON); err != nil {
		return 0, 0, err
	}
	var janela []bool
	_ = json.Unmarshal([]byte(janelaJSON), &janela) // janela inválida = começa vazia
	janela, nivel := atualizarNivel(janela, antes, nivelPergunta, acertou)
	janelaNova, _ := json.Marshal(janela)
	if _, err := tx.Exec("UPDATE topicos SET nivel = ?, janela = ? WHERE id = ?", nivel, string(janelaNova), topicoID); err != nil {
		return 0, 0, err
	}
	if nivel != antes {
		_, err := tx.Exec("INSERT INTO mudancas_nivel (topico_id, de, para, dia) VALUES (?, ?, ?, ?)", topicoID, antes, nivel, hojeTxt)
		if err != nil {
			return 0, 0, err
		}
	}
	return antes, nivel, nil
}

// InicioDeAmanha é quando vencem os cards criados pelo chat.
func InicioDeAmanha() time.Time { return fimDoDia(agora()) }

// Sequencia conta os dias seguidos com estudo, terminando hoje (ou ontem, se hoje ainda não estudou).
func Sequencia(tx *sql.Tx) (int, error) {
	linhas, err := tx.Query("SELECT DISTINCT dia FROM revisoes")
	if err != nil {
		return 0, err
	}
	defer linhas.Close()
	dias := map[string]bool{}
	for linhas.Next() {
		var d string
		if err := linhas.Scan(&d); err != nil {
			return 0, err
		}
		dias[d] = true
	}
	if err := linhas.Err(); err != nil {
		return 0, err
	}
	d := hoje()
	if !dias[dia(d)] {
		d = d.AddDate(0, 0, -1)
	}
	n := 0
	for dias[dia(d)] {
		n++
		d = d.AddDate(0, 0, -1)
	}
	return n, nil
}
