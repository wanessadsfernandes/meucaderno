package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"meucaderno/backend/ia"
)

// erroHTTP é um erro que já sabe o status HTTP. Quem o transforma em resposta é rota.
type erroHTTP struct {
	status int
	msg    string
}

func (e *erroHTTP) Error() string { return e.msg }

func falha(status int, formato string, args ...any) error {
	return &erroHTTP{status: status, msg: fmt.Sprintf(formato, args...)}
}

// invalido é o 422: o JSON chegou, mas algum campo não vale.
func invalido(formato string, args ...any) error {
	return falha(http.StatusUnprocessableEntity, formato, args...)
}

// rota adapta um handler que devolve error para http.Handler, respondendo o erro num só lugar.
func rota(h func(w http.ResponseWriter, r *http.Request) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			responderErro(w, r, err)
		}
	})
}

func responderErro(w http.ResponseWriter, r *http.Request, err error) {
	var eHTTP *erroHTTP
	var eIA *ia.Erro
	switch {
	case errors.Is(err, context.Canceled):
		return // a pessoa fechou a aba: não há a quem responder
	case errors.As(err, &eHTTP):
		escreverJSON(w, eHTTP.status, map[string]string{"detail": eHTTP.msg})
	case errors.As(err, &eIA):
		// 502: quem falhou foi a IA, não este servidor. "offline" avisa o frontend que é
		// falta de internet, para ele seguir sem a IA.
		escreverJSON(w, http.StatusBadGateway, erroIA{Detail: eIA.Msg, Offline: eIA.SemConexao})
	default:
		log.Printf("erro em %s %s: %v", r.Method, r.URL.Path, err)
		escreverJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Erro interno: " + err.Error()})
	}
}

// erroIA é o corpo de erro da IA; "offline" só aparece quando é true.
type erroIA struct {
	Detail  string `json:"detail"`
	Offline bool   `json:"offline,omitempty"`
}

func escreverJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, v any) error { return escreverJSON(w, http.StatusOK, v) }

var okTrue = map[string]bool{"ok": true}

// zeroHora como data de vencimento: InserirCard entende como "vence agora".
var zeroHora time.Time

// lerCorpo decodifica o JSON do corpo no tipo T. Corpo vazio vale como {}.
func lerCorpo[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var v T
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB basta e evita abusos
	err := json.NewDecoder(r.Body).Decode(&v)
	if err != nil && !errors.Is(err, io.EOF) {
		return v, invalido("Pedido inválido: %v", err)
	}
	return v, nil
}

func lerID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, invalido("Id inválido: %q", r.PathValue("id"))
	}
	return id, nil
}

// tamanho confere o comprimento de um texto em caracteres, não em bytes.
func tamanho(campo, texto string, minimo, maximo int) error {
	if n := utf8.RuneCountInString(texto); n < minimo || n > maximo {
		return invalido("O campo %s precisa ter de %d a %d caracteres.", campo, minimo, maximo)
	}
	return nil
}

// naoNulo troca uma fatia nil por uma vazia: nil vira null no JSON, e o frontend espera [].
func naoNulo[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
