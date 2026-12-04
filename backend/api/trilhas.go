package api

import (
	"database/sql"
	"net/http"
	"strings"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// itemSugerido é um item da trilha com o que a tela precisa saber sobre ele.
type itemSugerido struct {
	ia.ItemTrilha
	JaExiste bool `json:"ja_existe"`
	Sugerido bool `json:"sugerido"` // já vem marcado: um dos primeiros itens que você ainda não tem
}

func (s *Servidor) sugerirTrilha(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Objetivo string `json:"objetivo"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := tamanho("objetivo", p.Objetivo, 2, 300); err != nil {
		return err
	}

	var areas, existentes []string
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		var err error
		if areas, err = estudo.NomesAreas(tx); err != nil {
			return err
		}
		topicos, err := estudo.TopicosResumidos(tx)
		for _, t := range topicos {
			existentes = append(existentes, t.Nome)
		}
		return err
	})
	if err != nil {
		return err
	}

	trilha, err := s.ia.SugerirTrilha(r.Context(), p.Objetivo, areas, existentes)
	if err != nil {
		return err
	}
	nomes := map[string]bool{}
	for _, n := range existentes {
		nomes[strings.ToLower(n)] = true
	}
	itens := make([]itemSugerido, len(trilha.Itens))
	sugeridos := 0
	for i, item := range trilha.Itens {
		existe := nomes[strings.ToLower(strings.TrimSpace(item.Nome))]
		sugerido := !existe && sugeridos < estudo.SugeridosNaTrilha
		if sugerido {
			sugeridos++
		}
		itens[i] = itemSugerido{ItemTrilha: item, JaExiste: existe, Sugerido: sugerido}
	}
	return ok(w, map[string]any{"area": trilha.Area, "icone": trilha.Icone, "itens": itens})
}

func (s *Servidor) salvarTrilha(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Area  string          `json:"area"`
		Icone string          `json:"icone"`
		Itens []ia.ItemTrilha `json:"itens"`
	}](w, r)
	if err != nil {
		return err
	}
	if p.Icone == "" {
		p.Icone = "livro"
	}
	var ids []int64
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		areaID, err := estudo.AreaPorNome(tx, p.Area, p.Icone)
		if err != nil {
			return err
		}
		for _, item := range p.Itens {
			if strings.TrimSpace(item.Nome) == "" {
				continue
			}
			id, err := estudo.TopicoPorNome(tx, areaID, item.Nome, item.Descricao, "fila")
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// A IA prepara a aula e as primeiras perguntas em segundo plano; a resposta não espera.
	s.prepararTopicos(ids)
	return ok(w, map[string]any{"ok": true, "preparando": len(ids)})
}
