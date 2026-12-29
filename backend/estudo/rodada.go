package estudo

// Rodadas da preparação: a rodada é montada uma vez e guardada com os cards fixos; a próxima só é
// montada quando cada card dela já foi respondido (na rodada ou em qualquer outra revisão).

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
)

// Composicao diz de onde vêm os cards de uma rodada.
type Composicao struct {
	Vencidas int `json:"vencidas"`
	Novas    int `json:"novas"`
	Reforco  int `json:"reforco"`
	Total    int `json:"total"`
}

// montarRodada monta até TamanhoRodada cards dos assuntos da preparação (só dos fracos,
// com soFracos), alternando revisão e pergunta nova:
//   - as novas vêm em rodízio entre os assuntos, os mais fracos (e os não treinados) primeiro,
//     e ficam com pelo menos metade da rodada quando há revisões de sobra;
//   - as vencidas até hoje, as mais atrasadas primeiro;
//   - se ainda faltar, reforço: cards já vistos dos assuntos fracos que vencem logo.
func montarRodada(tx *sql.Tx, preparacaoID int64, soFracos bool) ([]Card, Composicao, error) {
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

// RodadaAberta é a rodada começada e ainda não terminada: quantos cards tinha, quantos já foram
// (card excluído conta como ido) e o que falta dela.
type RodadaAberta struct {
	Total  int        `json:"total"`
	Feitas int        `json:"feitas"`
	Faltam Composicao `json:"faltam"`
}

// ProximaRodada devolve o que falta da rodada aberta; sem rodada aberta, monta uma nova (só dos
// assuntos fracos, com soFracos) e a guarda.
func ProximaRodada(tx *sql.Tx, preparacaoID int64, soFracos bool) ([]Card, Composicao, error) {
	aberta, faltam, err := rodadaAberta(tx, preparacaoID)
	if err != nil {
		return nil, Composicao{}, err
	}
	if aberta != nil {
		return faltam, aberta.Faltam, nil
	}
	cards, comp, err := montarRodada(tx, preparacaoID, soFracos)
	if err != nil || len(cards) == 0 {
		return cards, comp, err
	}
	ids, _ := json.Marshal(idsDos(cards))
	_, err = tx.Exec("INSERT INTO preparacao_rodadas (preparacao_id, cards, criada_em) VALUES (?, ?, ?)",
		preparacaoID, string(ids), instante(agora()))
	if err != nil {
		return nil, Composicao{}, err
	}
	return cards, comp, nil
}

// rodadaAberta devolve a última rodada guardada e os cards que faltam nela, na ordem da rodada; nil
// se não há rodada ou se ela terminou. Falta o card que ainda existe e não foi respondido desde que
// a rodada começou.
func rodadaAberta(tx *sql.Tx, preparacaoID int64) (*RodadaAberta, []Card, error) {
	var idsJSON, criadaEm string
	err := tx.QueryRow("SELECT cards, criada_em FROM preparacao_rodadas WHERE preparacao_id = ? ORDER BY id DESC LIMIT 1",
		preparacaoID).Scan(&idsJSON, &criadaEm)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var ids []int64
	if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
		return nil, nil, err
	}
	marcas, args := marcadores(ids)
	faltam, err := consultarCards(tx, selectCard+" WHERE c.id IN ("+marcas+")"+
		" AND NOT EXISTS (SELECT 1 FROM revisoes v WHERE v.card_id = c.id AND v.revisado_em >= ?)",
		append(args, criadaEm)...)
	if err != nil || len(faltam) == 0 {
		return nil, nil, err
	}
	posicao := make(map[int64]int, len(ids))
	for i, id := range ids {
		posicao[id] = i
	}
	slices.SortFunc(faltam, func(a, b Card) int { return cmp.Compare(posicao[a.ID], posicao[b.ID]) })
	comp, err := composicaoDe(tx, faltam)
	if err != nil {
		return nil, nil, err
	}
	return &RodadaAberta{Total: len(ids), Feitas: len(ids) - len(faltam), Faltam: comp}, faltam, nil
}

// composicaoDe classifica cards já escolhidos como a montagem da rodada: novos, vencidos até hoje
// ou reforço (já vistos e ainda não vencidos).
func composicaoDe(tx *sql.Tx, cards []Card) (Composicao, error) {
	comp := Composicao{Total: len(cards)}
	marcas, args := marcadores(idsDos(cards))
	err := tx.QueryRow("SELECT COALESCE(SUM(novo = 1), 0), COALESCE(SUM(novo = 0 AND due < ?), 0) FROM cards WHERE id IN ("+marcas+")",
		append([]any{instante(fimDoDia(agora()))}, args...)...).Scan(&comp.Novas, &comp.Vencidas)
	comp.Reforco = comp.Total - comp.Novas - comp.Vencidas
	return comp, err
}

func idsDos(cards []Card) []int64 {
	ids := make([]int64, len(cards))
	for i, c := range cards {
		ids[i] = c.ID
	}
	return ids
}
