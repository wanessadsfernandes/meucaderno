package api

import (
	"database/sql"
	"net/http"
	"strconv"

	"meucaderno/backend/estudo"
)

func (s *Servidor) desempenho(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	dias := 30
	if v := q.Get("dias"); v != "" {
		var err error
		if dias, err = strconv.Atoi(v); err != nil || dias < 7 || dias > 365 {
			return invalido("dias precisa ser um número de 7 a 365.")
		}
	}
	var areaID int64
	if v := q.Get("area_id"); v != "" {
		var err error
		if areaID, err = strconv.ParseInt(v, 10, 64); err != nil {
			return invalido("area_id inválido.")
		}
	}
	var d *estudo.Desempenho
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		d, err = estudo.LerDesempenho(tx, dias, areaID)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, d)
}
