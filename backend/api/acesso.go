package api

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"meucaderno/backend/acesso"
)

const cookieSessao = "caderno_sessao"

// login liga o pacote acesso ao HTTP: cookie da sessão, IP de quem pede e as rotas /api/acesso.
type login struct {
	acesso       *acesso.Acesso
	atrasDeProxy bool // Render e afins: IP e HTTPS vêm dos cabeçalhos X-Forwarded-*
}

// ComLogin põe o login na frente do app: as rotas /api/acesso e, com o login valendo, sessão
// exigida no resto de /api. Os arquivos do frontend continuam livres (não têm dados).
func ComLogin(app http.Handler, a *acesso.Acesso, atrasDeProxy bool) http.Handler {
	l := &login{acesso: a, atrasDeProxy: atrasDeProxy}
	mux := http.NewServeMux()
	mux.Handle("GET /api/acesso", rotaAcesso(l.estado))
	mux.Handle("POST /api/acesso/criar", rotaAcesso(l.criar))
	mux.Handle("POST /api/acesso/entrar", rotaAcesso(l.entrar))
	mux.Handle("POST /api/acesso/sair", rotaAcesso(l.sair))
	mux.Handle("POST /api/acesso/senha", l.logado(l.trocarSenha))
	mux.Handle("GET /api/acesso/aparelhos", l.logado(l.aparelhos))
	mux.Handle("DELETE /api/acesso/aparelhos/{id}", l.logado(l.desconectar))
	mux.Handle("POST /api/acesso/sair-de-todos", l.logado(l.sairDeTodos))
	mux.Handle("/api/", l.exigirSessao(app))
	mux.Handle("/", app)
	return http.NewCrossOriginProtection().Handler(mux)
}

// corpoRecusa é o JSON de erro do login: o detail de sempre e os campos que as telas de entrar usam.
type corpoRecusa struct {
	Detail     string `json:"detail"`
	Login      bool   `json:"login,omitempty"`      // sem sessão válida: o frontend pede a senha
	Campo      string `json:"campo,omitempty"`      // campo do formulário com o problema
	Tentativas int    `json:"tentativas,omitempty"` // quantas faltam até a pausa
	Espera     int    `json:"espera,omitempty"`     // segundos até a pausa acabar
}

var statusDaRecusa = map[acesso.Motivo]int{
	acesso.Invalido:      http.StatusUnprocessableEntity,
	acesso.Incorreto:     http.StatusUnauthorized,
	acesso.EmPausa:       http.StatusTooManyRequests,
	acesso.Conflito:      http.StatusConflict,
	acesso.NaoEncontrado: http.StatusNotFound,
}

// rotaAcesso é a rota() do login: as recusas do pacote acesso viram corpoRecusa.
func rotaAcesso(h func(w http.ResponseWriter, r *http.Request) error) http.Handler {
	return rota(func(w http.ResponseWriter, r *http.Request) error {
		err := h(w, r)
		var recusa *acesso.Recusa
		if !errors.As(err, &recusa) {
			return err
		}
		if recusa.Espera > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(recusa.Espera))
		}
		return escreverJSON(w, statusDaRecusa[recusa.Motivo], corpoRecusa{
			Detail: recusa.Msg, Campo: recusa.Campo, Tentativas: recusa.Restam, Espera: recusa.Espera})
	})
}

// semSessao é o 401 com "login": true, que o frontend entende como "entre de novo".
func semSessao(w http.ResponseWriter) error {
	return escreverJSON(w, http.StatusUnauthorized, corpoRecusa{Detail: "Sua sessão terminou. Entre de novo para continuar.", Login: true})
}

func (l *login) exigirSessao(app http.Handler) http.Handler {
	if !l.acesso.Ativo() {
		return app
	}
	return rota(func(w http.ResponseWriter, r *http.Request) error {
		s, err := l.acesso.Sessao(lerToken(r))
		if err != nil {
			return err
		}
		if s == nil {
			return semSessao(w)
		}
		app.ServeHTTP(w, r)
		return nil
	})
}

// logado exige uma sessão válida e a passa para o handler.
func (l *login) logado(h func(w http.ResponseWriter, r *http.Request, s *acesso.Sessao) error) http.Handler {
	return rotaAcesso(func(w http.ResponseWriter, r *http.Request) error {
		if !l.acesso.Ativo() {
			return acesso.ErrDesligado
		}
		s, err := l.acesso.Sessao(lerToken(r))
		if err != nil {
			return err
		}
		if s == nil {
			return semSessao(w)
		}
		return h(w, r, s)
	})
}

func (l *login) estado(w http.ResponseWriter, r *http.Request) error {
	e, err := l.acesso.Estado(lerToken(r), l.ip(r))
	if err != nil {
		return err
	}
	return ok(w, e)
}

func (l *login) criar(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Codigo  string `json:"codigo"`
		Senha   string `json:"senha"`
		Repetir string `json:"repetir"`
		Lembrar bool   `json:"lembrar"`
	}](w, r)
	if err != nil {
		return err
	}
	e, err := l.acesso.Criar(l.navegador(r, p.Lembrar), p.Codigo, p.Senha, p.Repetir)
	if err != nil {
		return err
	}
	return l.abrir(w, r, e)
}

func (l *login) entrar(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Senha   string `json:"senha"`
		Lembrar bool   `json:"lembrar"`
	}](w, r)
	if err != nil {
		return err
	}
	e, err := l.acesso.Entrar(l.navegador(r, p.Lembrar), p.Senha)
	if err != nil {
		return err
	}
	return l.abrir(w, r, e)
}

// abrir grava o cookie da sessão nova e responde o estado já logado.
func (l *login) abrir(w http.ResponseWriter, r *http.Request, e *acesso.Entrada) error {
	http.SetCookie(w, l.cookie(r, e.Token, int(e.Validade.Seconds())))
	return ok(w, acesso.Estado{LoginAtivo: true, SenhaCriada: true, Logado: true})
}

func (l *login) sair(w http.ResponseWriter, r *http.Request) error {
	if err := l.acesso.Sair(lerToken(r)); err != nil {
		return err
	}
	http.SetCookie(w, l.cookie(r, "", -1))
	return ok(w, okTrue)
}

func (l *login) trocarSenha(w http.ResponseWriter, r *http.Request, s *acesso.Sessao) error {
	p, err := lerCorpo[struct {
		Atual   string `json:"atual"`
		Nova    string `json:"nova"`
		Repetir string `json:"repetir"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := l.acesso.TrocarSenha(s, l.ip(r), p.Atual, p.Nova, p.Repetir); err != nil {
		return err
	}
	return ok(w, okTrue)
}

func (l *login) aparelhos(w http.ResponseWriter, _ *http.Request, s *acesso.Sessao) error {
	lista, err := l.acesso.Aparelhos(s)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"aparelhos": lista})
}

func (l *login) desconectar(w http.ResponseWriter, r *http.Request, s *acesso.Sessao) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	if err := l.acesso.Desconectar(s, id); err != nil {
		return err
	}
	return ok(w, okTrue)
}

func (l *login) sairDeTodos(w http.ResponseWriter, r *http.Request, _ *acesso.Sessao) error {
	if err := l.acesso.SairDeTodos(); err != nil {
		return err
	}
	http.SetCookie(w, l.cookie(r, "", -1))
	return ok(w, okTrue)
}

// cookie da sessão. maxAge 0 é cookie de sessão (some quando o navegador fecha); -1 apaga.
func (l *login) cookie(r *http.Request, token string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: cookieSessao, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: l.https(r)}
}

func lerToken(r *http.Request) string {
	c, err := r.Cookie(cookieSessao)
	if err != nil {
		return ""
	}
	return c.Value
}

func (l *login) https(r *http.Request) bool {
	return r.TLS != nil || (l.atrasDeProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"))
}

// ip de quem pede. Atrás de um proxy, o RemoteAddr é o do proxy: vale o último endereço do
// X-Forwarded-For, o que o próprio proxy acrescentou (os anteriores o cliente pode inventar).
func (l *login) ip(r *http.Request) string {
	if l.atrasDeProxy {
		lista := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ultimo := strings.TrimSpace(lista[len(lista)-1]); ultimo != "" {
			return ultimo
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func (l *login) navegador(r *http.Request, lembrar bool) acesso.Navegador {
	return acesso.Navegador{IP: l.ip(r), UserAgent: r.UserAgent(), Lembrar: lembrar}
}
