package estudo

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"time"
)

// Desempenho alimenta a aba de mesmo nome. Campos *int ficam null quando não há revisões
// para calcular.
type Desempenho struct {
	Acerto        *int            `json:"acerto"`
	Delta         *int            `json:"delta"`
	Cards         int             `json:"cards"`
	DiasComEstudo int             `json:"dias_com_estudo"`
	Dias          int             `json:"dias"`
	Sequencia     int             `json:"sequencia"`
	PorArea       []CardsPorArea  `json:"por_area"`
	Calendario    []CardsPorDia   `json:"calendario"`
	Semanas       []AcertoSemana  `json:"semanas"`
	Previsao      []PrevisaoDia   `json:"previsao"`
	Topicos       []NivelDoTopico `json:"topicos"`
	RegraNivel    string          `json:"regra_nivel"` // como o nível sobe e desce, em uma frase
}

type CardsPorArea struct {
	Area  string `json:"area"`
	Slot  *int   `json:"slot"` // nil em "Outras"
	Cards int    `json:"cards"`
}

type CardsPorDia struct {
	Dia   string `json:"dia"`
	Cards int    `json:"cards"`
}

type AcertoSemana struct {
	Semana string `json:"semana"`
	Rotulo string `json:"rotulo"`
	Acerto *int   `json:"acerto"`
}

type PrevisaoDia struct {
	Rotulo string `json:"rotulo"`
	Cards  int    `json:"cards"`
}

type NivelDoTopico struct {
	ID        int64  `json:"id"`
	Nome      string `json:"nome"`
	Area      string `json:"area"`
	Slot      int    `json:"slot"`
	Nivel     int    `json:"nivel"`
	Acerto    *int   `json:"acerto"`
	Tendencia string `json:"tendencia"` // sobe, desce ou igual
	Texto     string `json:"texto"`
	Reforcar  bool   `json:"reforcar"` // vai mal: a tela oferece "Reforçar agora" (regras.go)
}

type revisao struct {
	nota     int
	dia      string
	topicoID int64
	area     string
	slot     int
}

// pct é a porcentagem de notas Bom ou Fácil; nil se não houver notas.
func pct(notas []int) *int {
	if len(notas) == 0 {
		return nil
	}
	certas := 0
	for _, n := range notas {
		if n >= 3 {
			certas++
		}
	}
	v := int(math.Round(100 * float64(certas) / float64(len(notas))))
	return &v
}

// LerDesempenho calcula os números do período (dias) e, se areaID != 0, só de uma área.
func LerDesempenho(tx *sql.Tx, dias int, areaID int64) (*Desempenho, error) {
	dHoje := hoje()
	inicio := dHoje.AddDate(0, 0, -(dias - 1))
	inicioAnt := inicio.AddDate(0, 0, -dias)
	calInicio := segunda(dHoje).AddDate(0, 0, -14*7) // calendário: 15 semanas começando numa segunda
	desde := inicioAnt
	if calInicio.Before(desde) {
		desde = calInicio
	}

	filtro, filtroArgs := "", []any{}
	if areaID != 0 {
		filtro, filtroArgs = " AND a.id = ?", []any{areaID}
	}

	revs, err := lerRevisoes(tx, dia(desde), filtro, filtroArgs)
	if err != nil {
		return nil, err
	}
	inicioTxt, inicioAntTxt := dia(inicio), dia(inicioAnt)
	var noPeriodo []revisao
	var notasPeriodo, notasAnteriores []int
	for _, r := range revs {
		switch {
		case r.dia >= inicioTxt:
			noPeriodo = append(noPeriodo, r)
			notasPeriodo = append(notasPeriodo, r.nota)
		case r.dia >= inicioAntTxt:
			notasAnteriores = append(notasAnteriores, r.nota)
		}
	}

	d := &Desempenho{Acerto: pct(notasPeriodo), Cards: len(noPeriodo), Dias: dias, RegraNivel: RegraDeNivel}
	if ant := pct(notasAnteriores); d.Acerto != nil && ant != nil {
		delta := *d.Acerto - *ant
		d.Delta = &delta
	}
	diasEstudo := map[string]bool{}
	for _, r := range noPeriodo {
		diasEstudo[r.dia] = true
	}
	d.DiasComEstudo = len(diasEstudo)
	if d.Sequencia, err = Sequencia(tx); err != nil {
		return nil, err
	}

	d.PorArea = porArea(noPeriodo)
	d.Calendario = calendario(revs, calInicio, dHoje)
	d.Semanas = semanas(revs, dHoje)
	if d.Previsao, err = previsao(tx, dHoje, filtro, filtroArgs); err != nil {
		return nil, err
	}
	if d.Topicos, err = niveisDosTopicos(tx, dHoje, noPeriodo, filtro, filtroArgs); err != nil {
		return nil, err
	}
	return d, nil
}

func lerRevisoes(tx *sql.Tx, desde, filtro string, filtroArgs []any) ([]revisao, error) {
	args := append([]any{desde}, filtroArgs...)
	linhas, err := tx.Query(`
		SELECT r.nota, r.dia, r.topico_id, a.nome, a.slot
		FROM revisoes r JOIN topicos t ON t.id = r.topico_id JOIN areas a ON a.id = t.area_id
		WHERE r.dia >= ?`+filtro, args...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var revs []revisao
	for linhas.Next() {
		var r revisao
		if err := linhas.Scan(&r.nota, &r.dia, &r.topicoID, &r.area, &r.slot); err != nil {
			return nil, err
		}
		revs = append(revs, r)
	}
	return revs, linhas.Err()
}

// porArea conta cards por área (as 6 maiores; o resto vira "Outras").
func porArea(revs []revisao) []CardsPorArea {
	contagem := map[string]*CardsPorArea{}
	ordem := []string{} // ordem de chegada, para desempate estável
	for _, r := range revs {
		if _, ok := contagem[r.area]; !ok {
			slot := r.slot
			contagem[r.area] = &CardsPorArea{Area: r.area, Slot: &slot}
			ordem = append(ordem, r.area)
		}
		contagem[r.area].Cards++
	}
	lista := make([]CardsPorArea, 0, len(ordem))
	for _, nome := range ordem {
		lista = append(lista, *contagem[nome])
	}
	sort.SliceStable(lista, func(i, j int) bool { return lista[i].Cards > lista[j].Cards })
	if len(lista) > 6 {
		outras := CardsPorArea{Area: "Outras"}
		for _, a := range lista[6:] {
			outras.Cards += a.Cards
		}
		lista = append(lista[:6], outras)
	}
	return lista
}

func calendario(revs []revisao, inicio, fim time.Time) []CardsPorDia {
	porDia := map[string]int{}
	for _, r := range revs {
		porDia[r.dia]++
	}
	lista := []CardsPorDia{}
	for d := inicio; !d.After(fim); d = d.AddDate(0, 0, 1) {
		lista = append(lista, CardsPorDia{Dia: dia(d), Cards: porDia[dia(d)]})
	}
	return lista
}

// semanas: acerto das últimas 8 semanas (segunda a domingo).
func semanas(revs []revisao, dHoje time.Time) []AcertoSemana {
	notas := map[string][]int{}
	for _, r := range revs {
		s := dia(segunda(lerDia(r.dia)))
		notas[s] = append(notas[s], r.nota)
	}
	lista := []AcertoSemana{}
	for i := 7; i >= 0; i-- {
		s := segunda(dHoje).AddDate(0, 0, -7*i)
		lista = append(lista, AcertoSemana{Semana: dia(s), Rotulo: s.Format("02/01"), Acerto: pct(notas[dia(s)])})
	}
	return lista
}

// previsao: cards já estudados (e os do chat) que vencem nos próximos 7 dias; "Hoje" inclui os atrasados.
func previsao(tx *sql.Tx, dHoje time.Time, filtro string, filtroArgs []any) ([]PrevisaoDia, error) {
	limite := instante(fimDoDia(dHoje.AddDate(0, 0, 6)))
	args := append([]any{limite}, filtroArgs...)
	linhas, err := tx.Query(`
		SELECT c.due FROM cards c JOIN topicos t ON t.id = c.topico_id JOIN areas a ON a.id = t.area_id
		WHERE (c.novo = 0 OR c.origem = 'chat') AND t.status = 'ativo' AND c.due < ?`+filtro, args...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	porDia := make([]int, 7)
	for linhas.Next() {
		var due string
		if err := linhas.Scan(&due); err != nil {
			return nil, err
		}
		porDia[max(0, min(6, diasEntre(dHoje, lerInstante(due))))]++
	}
	if err := linhas.Err(); err != nil {
		return nil, err
	}
	lista := make([]PrevisaoDia, 7)
	for i := range lista {
		lista[i] = PrevisaoDia{Rotulo: rotuloDia(dHoje.AddDate(0, 0, i), dHoje), Cards: porDia[i]}
	}
	return lista, nil
}

// niveisDosTopicos: nível atual, acerto no período e a tendência dos últimos 7 dias.
func niveisDosTopicos(tx *sql.Tx, dHoje time.Time, noPeriodo []revisao, filtro string, filtroArgs []any) ([]NivelDoTopico, error) {
	semanaAtras := dia(dHoje.AddDate(0, 0, -6))

	type mudanca struct{ de, para int }
	ultimas := map[int64]mudanca{}
	linhas, err := tx.Query("SELECT topico_id, de, para FROM mudancas_nivel WHERE dia >= ? ORDER BY id", semanaAtras)
	if err != nil {
		return nil, err
	}
	for linhas.Next() {
		var id int64
		var m mudanca
		if err := linhas.Scan(&id, &m.de, &m.para); err != nil {
			linhas.Close()
			return nil, err
		}
		ultimas[id] = m // a última mudança da semana vence
	}
	linhas.Close()

	notas := map[int64][]int{}
	for _, r := range noPeriodo {
		notas[r.topicoID] = append(notas[r.topicoID], r.nota)
	}

	linhas, err = tx.Query(`
		SELECT t.id, t.nome, t.nivel, COALESCE(t.iniciado_em, ''), a.nome, a.slot
		FROM topicos t JOIN areas a ON a.id = t.area_id WHERE t.status = 'ativo'`+filtro, filtroArgs...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []NivelDoTopico{}
	for linhas.Next() {
		var t NivelDoTopico
		var iniciado string
		if err := linhas.Scan(&t.ID, &t.Nome, &t.Nivel, &iniciado, &t.Area, &t.Slot); err != nil {
			return nil, err
		}
		t.Acerto = pct(notas[t.ID])
		m, mudou := ultimas[t.ID]
		switch {
		case mudou && m.para > m.de:
			t.Tendencia, t.Texto = "sobe", fmt.Sprintf("subiu para o %d", m.para)
		case mudou:
			t.Tendencia, t.Texto = "desce", fmt.Sprintf("voltou para o %d", m.para)
		case iniciado != "" && iniciado >= semanaAtras:
			n := diasEntre(lerDia(iniciado), dHoje)
			t.Tendencia = "igual"
			switch n {
			case 0:
				t.Texto = "começou hoje"
			case 1:
				t.Texto = "começou há 1 dia"
			default:
				t.Texto = fmt.Sprintf("começou há %d dias", n)
			}
		default:
			t.Tendencia, t.Texto = "igual", "estável"
		}
		t.Reforcar = PrecisaReforco(t.Acerto, t.Tendencia)
		lista = append(lista, t)
	}
	// sem acerto vai para o fim; o resto, do maior acerto para o menor
	sort.SliceStable(lista, func(i, j int) bool {
		a, b := lista[i].Acerto, lista[j].Acerto
		if (a == nil) != (b == nil) {
			return b == nil
		}
		return a != nil && *a > *b
	})
	return lista, linhas.Err()
}
