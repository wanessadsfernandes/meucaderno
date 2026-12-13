// Package acesso cuida do login de conta única: a senha, as sessões de cada aparelho e a pausa
// depois de muitas tentativas erradas. Não conhece HTTP: quem fala com o navegador é o pacote api.
package acesso

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"sync"
	"time"

	"meucaderno/backend/estudo"
)

// agora é variável para os testes poderem trocar o relógio.
var agora = time.Now

// FixarRelogio troca o relógio do pacote e devolve a função que desfaz a troca (para testes de
// outros pacotes).
func FixarRelogio(fn func() time.Time) (desfazer func()) {
	antes := agora
	agora = fn
	return func() { agora = antes }
}

// Motivo diz por que um pedido de login foi recusado.
type Motivo int

const (
	Invalido      Motivo = iota // a senha nova não cumpre as regras
	Incorreto                   // senha ou código errado
	EmPausa                     // tentativas erradas demais
	Conflito                    // o pedido não cabe agora (senha já criada, login desligado)
	NaoEncontrado               // o aparelho já saiu
)

// Recusa é um pedido negado, com a mensagem pronta para a tela.
type Recusa struct {
	Motivo Motivo
	Msg    string
	Campo  string // campo do formulário com o problema
	Restam int    // Incorreto: tentativas até a pausa
	Espera int    // EmPausa: segundos até a pausa acabar
}

func (r *Recusa) Error() string { return r.Msg }

// ErrDesligado: o servidor roda sem login (LOGIN=nao, ou auto num HOST de loopback).
var ErrDesligado = &Recusa{Motivo: Conflito, Msg: "O login está desligado neste servidor."}

// LoginValendo diz se o app pede senha: "auto" pede quando ele está exposto (veja Exposto),
// "sim" sempre e "nao" nunca.
func LoginValendo(modo string, exposto bool) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(modo)) {
	case "auto":
		return exposto, nil
	case "sim":
		return true, nil
	case "nao", "não":
		return false, nil
	}
	return false, fmt.Errorf("LOGIN=%q não vale: use auto, sim ou nao", modo)
}

// Exposto diz se o app pode ser alcançado de fora do computador: HOST fora do loopback ou um
// proxy na frente (um túnel, o Render), que leva para fora mesmo um HOST 127.0.0.1.
func Exposto(host string, atrasDeProxy bool) bool {
	if atrasDeProxy {
		return true
	}
	if strings.EqualFold(host, "localhost") {
		return false
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip == nil || !ip.IsLoopback()
}

// Acesso guarda o banco e o que só vive na memória: o código do primeiro acesso e as tentativas.
type Acesso struct {
	banco      *estudo.Banco
	ativo      bool
	tentativas tentativas
	// conferindo põe em fila as conferências de senha e de código, para tentativas simultâneas não
	// passarem do limite antes de a pausa começar. Também protege codigo.
	conferindo sync.Mutex
	codigo     string // vazio quando a senha já existe
}

// Navegador é o que vem do aparelho junto com a senha.
type Navegador struct {
	IP        string
	UserAgent string
	Lembrar   bool
}

// Estado é o que a tela precisa para escolher entre o app, entrar e o primeiro acesso.
type Estado struct {
	LoginAtivo  bool         `json:"login_ativo"`
	SenhaCriada bool         `json:"senha_criada"`
	Logado      bool         `json:"logado"`
	Espera      int          `json:"espera,omitempty"`       // segundos de pausa que faltam para este IP
	RegrasSenha *RegrasSenha `json:"regras_senha,omitempty"` // só enquanto não há senha
}

// Novo prepara o login. Valendo o login e sem senha criada, sorteia o código do primeiro acesso.
func Novo(banco *estudo.Banco, ativo bool) (*Acesso, error) {
	a := &Acesso{banco: banco, ativo: ativo, tentativas: tentativas{porIP: map[string]*erros{}}}
	if !ativo {
		return a, nil
	}
	hash, err := a.lerHash()
	if err != nil {
		return nil, err
	}
	if hash == "" {
		a.codigo = novoCodigo()
	}
	return a, nil
}

// Redefinir apaga a senha e desconecta todos os aparelhos (REDEFINIR_SENHA=1).
func Redefinir(banco *estudo.Banco) error {
	return banco.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM conta"); err != nil {
			return err
		}
		_, err := tx.Exec("DELETE FROM sessoes")
		return err
	})
}

// Ativo diz se o login vale neste servidor.
func (a *Acesso) Ativo() bool { return a.ativo }

// Codigo é o código do primeiro acesso, para o log do servidor; vazio se a senha já existe.
func (a *Acesso) Codigo() string {
	a.conferindo.Lock()
	defer a.conferindo.Unlock()
	return a.codigo
}

// Estado do login para quem tem este token e vem deste IP.
func (a *Acesso) Estado(token, ip string) (Estado, error) {
	if !a.ativo {
		return Estado{}, nil
	}
	hash, err := a.lerHash()
	if err != nil {
		return Estado{}, err
	}
	s, err := a.Sessao(token)
	if err != nil {
		return Estado{}, err
	}
	e := Estado{LoginAtivo: true, SenhaCriada: hash != "", Logado: s != nil, Espera: segundos(a.tentativas.espera(ip))}
	if !e.SenhaCriada {
		e.RegrasSenha = &regras
	}
	return e, nil
}

// Criar cria a senha no primeiro acesso, se o código do log conferir, e já abre a sessão.
func (a *Acesso) Criar(nav Navegador, codigo, senha, repetir string) (*Entrada, error) {
	if !a.ativo {
		return nil, ErrDesligado
	}
	a.conferindo.Lock()
	defer a.conferindo.Unlock()
	if err := a.emPausa(nav.IP); err != nil {
		return nil, err
	}
	if a.codigo == "" {
		return nil, &Recusa{Motivo: Conflito, Msg: "A senha já foi criada. Entre com ela."}
	}
	if !codigoConfere(codigo, a.codigo) {
		return nil, a.errou(nav.IP, "codigo", "Código de acesso incorreto.")
	}
	if err := conferirSenha(senha, repetir, "senha"); err != nil {
		return nil, err
	}
	hash, err := gerarHash(senha)
	if err != nil {
		return nil, err
	}
	var e *Entrada
	err = a.banco.Transacao(func(tx *sql.Tx) (err error) {
		if _, err = tx.Exec("INSERT INTO conta (id, senha_hash, criada_em) VALUES (1, ?, ?)", hash, instante(agora())); err != nil {
			return err
		}
		e, err = abrirSessao(tx, nav.UserAgent, nav.Lembrar)
		return err
	})
	if err != nil {
		return nil, err
	}
	a.codigo = ""
	a.tentativas.acertou(nav.IP)
	return e, nil
}

// Entrar confere a senha e abre a sessão do aparelho.
func (a *Acesso) Entrar(nav Navegador, senha string) (*Entrada, error) {
	if !a.ativo {
		return nil, ErrDesligado
	}
	a.conferindo.Lock()
	defer a.conferindo.Unlock()
	if err := a.emPausa(nav.IP); err != nil {
		return nil, err
	}
	hash, err := a.lerHash()
	if err != nil {
		return nil, err
	}
	if hash == "" {
		return nil, &Recusa{Motivo: Conflito, Msg: "Ainda não há senha. Crie a senha com o código de acesso."}
	}
	if !senhaConfere(hash, senha) {
		return nil, a.errou(nav.IP, "senha", "Senha incorreta.")
	}
	var e *Entrada
	err = a.banco.Transacao(func(tx *sql.Tx) (err error) {
		e, err = abrirSessao(tx, nav.UserAgent, nav.Lembrar)
		return err
	})
	if err != nil {
		return nil, err
	}
	a.tentativas.acertou(nav.IP)
	return e, nil
}

// Sessao devolve a sessão do token, ou nil se ela não existe, venceu ou o login está desligado.
func (a *Acesso) Sessao(token string) (*Sessao, error) {
	if !a.ativo || token == "" {
		return nil, nil
	}
	var s *Sessao
	err := a.banco.Transacao(func(tx *sql.Tx) (err error) {
		s, err = sessaoDoToken(tx, token)
		return err
	})
	return s, err
}

// Sair fecha a sessão deste token.
func (a *Acesso) Sair(token string) error {
	return a.banco.Transacao(func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM sessoes WHERE token_hash = ?", hashDoToken(token))
		return err
	})
}

// TrocarSenha troca a senha conferindo a atual e desconecta os outros aparelhos.
func (a *Acesso) TrocarSenha(s *Sessao, ip, atual, nova, repetir string) error {
	a.conferindo.Lock()
	defer a.conferindo.Unlock()
	if err := a.emPausa(ip); err != nil {
		return err
	}
	hash, err := a.lerHash()
	if err != nil {
		return err
	}
	if !senhaConfere(hash, atual) {
		return a.errou(ip, "atual", "Senha atual incorreta.")
	}
	if err := conferirSenha(nova, repetir, "nova"); err != nil {
		return err
	}
	if hash, err = gerarHash(nova); err != nil {
		return err
	}
	err = a.banco.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec("UPDATE conta SET senha_hash = ? WHERE id = 1", hash); err != nil {
			return err
		}
		_, err := tx.Exec("DELETE FROM sessoes WHERE id <> ?", s.ID)
		return err
	})
	if err != nil {
		return err
	}
	a.tentativas.acertou(ip)
	return nil
}

// Aparelhos lista as sessões abertas, com a de quem pediu primeiro.
func (a *Acesso) Aparelhos(s *Sessao) ([]Aparelho, error) {
	var lista []Aparelho
	err := a.banco.Transacao(func(tx *sql.Tx) (err error) {
		lista, err = listarAparelhos(tx, s.ID)
		return err
	})
	return lista, err
}

// Desconectar fecha a sessão de outro aparelho (por exemplo, um tablet perdido).
func (a *Acesso) Desconectar(s *Sessao, id int64) error {
	if id == s.ID {
		return &Recusa{Motivo: Invalido, Msg: "Este é o aparelho que você está usando: para sair dele, use “Sair deste aparelho”."}
	}
	return a.banco.Transacao(func(tx *sql.Tx) error {
		res, err := tx.Exec("DELETE FROM sessoes WHERE id = ?", id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return &Recusa{Motivo: NaoEncontrado, Msg: "Esse aparelho já não está conectado."}
		}
		return nil
	})
}

// SairDeTodos fecha todas as sessões, inclusive a de quem pediu.
func (a *Acesso) SairDeTodos() error {
	return a.banco.Transacao(func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM sessoes")
		return err
	})
}

// lerHash devolve o hash da senha, ou "" se ela ainda não foi criada.
func (a *Acesso) lerHash() (hash string, err error) {
	err = a.banco.Transacao(func(tx *sql.Tx) error {
		err := tx.QueryRow("SELECT senha_hash FROM conta WHERE id = 1").Scan(&hash)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	return hash, err
}

func (a *Acesso) emPausa(ip string) error {
	if d := a.tentativas.espera(ip); d > 0 {
		return recusaPausa(d)
	}
	return nil
}

// errou conta a tentativa errada e devolve a recusa: quantas faltam ou, na última, a pausa.
func (a *Acesso) errou(ip, campo, msg string) error {
	restam := a.tentativas.errou(ip)
	if restam == 0 {
		return recusaPausa(pausa)
	}
	palavra := "tentativas"
	if restam == 1 {
		palavra = "tentativa"
	}
	return &Recusa{Motivo: Incorreto, Campo: campo, Restam: restam,
		Msg: fmt.Sprintf("%s Mais %d %s antes de uma pausa de %d minutos.", msg, restam, palavra, int(pausa.Minutes()))}
}

func recusaPausa(d time.Duration) *Recusa {
	return &Recusa{Motivo: EmPausa, Espera: segundos(d),
		Msg: fmt.Sprintf("Foram %d tentativas erradas seguidas. Tente de novo em %d min.", maxTentativas, int(math.Ceil(d.Minutes())))}
}

func segundos(d time.Duration) int { return int(math.Ceil(d.Seconds())) }
