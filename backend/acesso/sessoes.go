package acesso

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

const (
	duracaoCurta = 24 * time.Hour      // sem "lembrar deste aparelho"
	duracaoLonga = 30 * 24 * time.Hour // com "lembrar deste aparelho"
	// ultimo_uso só é regravado depois deste tempo, para não escrever no banco a cada pedido.
	intervaloUso = time.Minute
)

// Sessao é uma sessão válida, de quem fez o pedido.
type Sessao struct{ ID int64 }

// Entrada é a sessão que acabou de abrir. O token vai só no cookie; o banco guarda o hash.
type Entrada struct {
	Token string
	// Validade do cookie. Zero: cookie de sessão, que some quando o navegador fecha.
	Validade time.Duration
}

// Aparelho é uma sessão aberta, como aparece no menu da conta.
type Aparelho struct {
	ID        int64     `json:"id"`
	Nome      string    `json:"nome"` // sistema e navegador: "Windows · Edge"
	Tipo      string    `json:"tipo"` // computador, celular ou tablet
	UltimoUso time.Time `json:"ultimo_uso"`
	Este      bool      `json:"este"` // o aparelho que pediu a lista
}

// abrirSessao cria a sessão de um aparelho e aproveita para apagar as vencidas.
func abrirSessao(tx *sql.Tx, userAgent string, lembrar bool) (*Entrada, error) {
	bruto := make([]byte, 32)
	rand.Read(bruto)
	e := &Entrada{Token: base64.RawURLEncoding.EncodeToString(bruto)}
	duracao := duracaoCurta
	if lembrar {
		e.Validade, duracao = duracaoLonga, duracaoLonga
	}
	t := agora()
	if _, err := tx.Exec("DELETE FROM sessoes WHERE expira_em <= ?", instante(t)); err != nil {
		return nil, err
	}
	nome, tipo := descreverAparelho(userAgent)
	_, err := tx.Exec(`INSERT INTO sessoes (token_hash, aparelho, tipo, criado_em, ultimo_uso, expira_em)
		VALUES (?, ?, ?, ?, ?, ?)`, hashDoToken(e.Token), nome, tipo, instante(t), instante(t), instante(t.Add(duracao)))
	return e, err
}

// sessaoDoToken acha a sessão do token; nil se ela não existe ou venceu.
func sessaoDoToken(tx *sql.Tx, token string) (*Sessao, error) {
	var id int64
	var expira, uso string
	err := tx.QueryRow("SELECT id, expira_em, ultimo_uso FROM sessoes WHERE token_hash = ?", hashDoToken(token)).Scan(&id, &expira, &uso)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t := agora()
	if !lerInstante(expira).After(t) {
		_, err = tx.Exec("DELETE FROM sessoes WHERE id = ?", id)
		return nil, err
	}
	if t.Sub(lerInstante(uso)) >= intervaloUso {
		if _, err = tx.Exec("UPDATE sessoes SET ultimo_uso = ? WHERE id = ?", instante(t), id); err != nil {
			return nil, err
		}
	}
	return &Sessao{ID: id}, nil
}

func listarAparelhos(tx *sql.Tx, atual int64) ([]Aparelho, error) {
	linhas, err := tx.Query(`SELECT id, aparelho, tipo, ultimo_uso FROM sessoes WHERE expira_em > ?
		ORDER BY id = ? DESC, ultimo_uso DESC`, instante(agora()), atual)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []Aparelho{}
	for linhas.Next() {
		var a Aparelho
		var uso string
		if err := linhas.Scan(&a.ID, &a.Nome, &a.Tipo, &uso); err != nil {
			return nil, err
		}
		a.UltimoUso, a.Este = lerInstante(uso), a.ID == atual
		lista = append(lista, a)
	}
	return lista, linhas.Err()
}

func hashDoToken(token string) string {
	soma := sha256.Sum256([]byte(token))
	return hex.EncodeToString(soma[:])
}

// Instantes em UTC e largura fixa: comparar os textos no SQL é comparar as datas.
func instante(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func lerInstante(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// A ordem importa: o Edge e o Opera também dizem "Chrome", e o Chrome também diz "Safari".
var navegadores = []struct{ marca, nome string }{
	{"Edg", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser", "Samsung Internet"}, {"Firefox/", "Firefox"},
	{"FxiOS", "Firefox"}, {"CriOS", "Chrome"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"},
}

// descreverAparelho tira do User-Agent o nome ("Android · Chrome") e o tipo do aparelho.
func descreverAparelho(ua string) (nome, tipo string) {
	sistema, tipo := "", "computador"
	switch {
	case strings.Contains(ua, "iPhone"):
		sistema, tipo = "iPhone", "celular"
	case strings.Contains(ua, "iPad"):
		sistema, tipo = "iPad", "tablet"
	case strings.Contains(ua, "Android"):
		sistema, tipo = "Android", "tablet"
		if strings.Contains(ua, "Mobile") {
			tipo = "celular"
		}
	case strings.Contains(ua, "Windows"):
		sistema = "Windows"
	case strings.Contains(ua, "Macintosh"):
		sistema = "Mac"
	case strings.Contains(ua, "CrOS"):
		sistema = "ChromeOS"
	case strings.Contains(ua, "Linux"):
		sistema = "Linux"
	}
	var partes []string
	if sistema != "" {
		partes = append(partes, sistema)
	}
	for _, n := range navegadores {
		if strings.Contains(ua, n.marca) {
			partes = append(partes, n.nome)
			break
		}
	}
	if len(partes) == 0 {
		return "Aparelho desconhecido", tipo
	}
	return strings.Join(partes, " · "), tipo
}
