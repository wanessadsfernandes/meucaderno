package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"meucaderno/backend/acesso"
	"meucaderno/backend/estudo"
)

const (
	uaWindows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0"
	uaCelular = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"
	senhaBoa  = "lua-cheia-no-mar"
)

// aparelho faz pedidos guardando o cookie da sessão, como um navegador.
type aparelho struct {
	t          *testing.T
	handler    http.Handler
	ip, ua     string
	cabecalhos map[string]string
	cookie     *http.Cookie // o último cookie de sessão recebido
}

func (a *aparelho) pedir(metodo, caminho string, corpo any) *httptest.ResponseRecorder {
	a.t.Helper()
	b, _ := json.Marshal(corpo)
	if corpo == nil {
		b = nil
	}
	req := httptest.NewRequest(metodo, caminho, bytes.NewReader(b))
	req.RemoteAddr = a.ip + ":51000"
	req.Header.Set("User-Agent", a.ua)
	for k, v := range a.cabecalhos {
		req.Header.Set(k, v)
	}
	if a.cookie != nil && a.cookie.MaxAge >= 0 {
		req.AddCookie(&http.Cookie{Name: a.cookie.Name, Value: a.cookie.Value})
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieSessao {
			a.cookie = c
		}
	}
	return rec
}

// status confere o status e devolve o corpo JSON como map.
func (a *aparelho) status(metodo, caminho string, corpo any, quer int) map[string]any {
	a.t.Helper()
	rec := a.pedir(metodo, caminho, corpo)
	if rec.Code != quer {
		a.t.Fatalf("%s %s: status %d, queria %d: %s", metodo, caminho, rec.Code, quer, rec.Body)
	}
	var v map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &v)
	return v
}

// servidorComLogin sobe o app inteiro com o login valendo e o relógio do login parado.
func servidorComLogin(t *testing.T, atrasDeProxy bool) (h http.Handler, login *acesso.Acesso, avancar func(time.Duration)) {
	t.Helper()
	banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banco.Fechar() })
	instante := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	t.Cleanup(acesso.FixarRelogio(func() time.Time { return instante }))
	if login, err = acesso.Novo(banco, true); err != nil {
		t.Fatal(err)
	}
	frontend := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>meu caderno</title>")}}
	h = ComLogin(Novo(banco, iaFalsa{}, frontend), login, atrasDeProxy)
	return h, login, func(d time.Duration) { instante = instante.Add(d) }
}

// criarSenha faz o primeiro acesso pelo aparelho, que já sai logado.
func criarSenha(t *testing.T, a *aparelho, login *acesso.Acesso, lembrar bool) {
	t.Helper()
	a.status("POST", "/api/acesso/criar", map[string]any{
		"codigo": login.Codigo(), "senha": senhaBoa, "repetir": senhaBoa, "lembrar": lembrar}, 200)
}

func TestPrimeiroAcessoPelaAPI(t *testing.T) {
	h, login, _ := servidorComLogin(t, false)
	pc := &aparelho{t: t, handler: h, ip: "10.0.0.1", ua: uaWindows}

	// Os arquivos do frontend não têm dados: abrem sem sessão. A API não.
	if rec := pc.pedir("GET", "/", nil); rec.Code != 200 {
		t.Fatalf("frontend sem sessão: %d", rec.Code)
	}
	if corpo := pc.status("GET", "/api/estado", nil, 401); corpo["login"] != true {
		t.Fatalf("sem sessão, a API devia pedir login: %v", corpo)
	}
	e := pc.status("GET", "/api/acesso", nil, 200)
	regras, _ := e["regras_senha"].(map[string]any)
	if e["login_ativo"] != true || e["senha_criada"] != false || e["logado"] != false || regras["minimo"] != 10.0 {
		t.Fatalf("estado do primeiro acesso: %v", e)
	}

	corpo := pc.status("POST", "/api/acesso/criar", map[string]any{"codigo": "LUA-0000-SOL", "senha": senhaBoa, "repetir": senhaBoa}, 401)
	if corpo["campo"] != "codigo" || corpo["tentativas"] != 4.0 || corpo["login"] != nil {
		t.Errorf("código errado: %v", corpo)
	}
	corpo = pc.status("POST", "/api/acesso/criar", map[string]any{"codigo": login.Codigo(), "senha": "curta", "repetir": "curta"}, 422)
	if corpo["campo"] != "senha" {
		t.Errorf("senha fraca: %v", corpo)
	}
	if pc.cookie != nil {
		t.Fatal("pedido recusado não pode abrir sessão")
	}

	criarSenha(t, pc, login, true)
	c := pc.cookie
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure || c.MaxAge != 30*24*3600 {
		t.Fatalf("cookie da sessão: %+v", c)
	}
	pc.status("GET", "/api/estado", nil, 200)
	if e := pc.status("GET", "/api/acesso", nil, 200); e["logado"] != true || e["regras_senha"] != nil {
		t.Errorf("estado logado: %v", e)
	}
	pc.status("POST", "/api/acesso/criar", map[string]any{"codigo": "x", "senha": senhaBoa, "repetir": senhaBoa}, 409)

	// Sem "lembrar": cookie de sessão, sem Max-Age.
	celular := &aparelho{t: t, handler: h, ip: "10.0.0.2", ua: uaCelular}
	celular.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 200)
	if celular.cookie.MaxAge != 0 {
		t.Errorf("sem lembrar, o cookie devia ser de sessão: %+v", celular.cookie)
	}

	// Sair apaga o cookie e fecha a sessão no servidor.
	token := pc.cookie.Value
	pc.status("POST", "/api/acesso/sair", nil, 200)
	if pc.cookie.MaxAge >= 0 {
		t.Errorf("sair devia apagar o cookie: %+v", pc.cookie)
	}
	pc.cookie = &http.Cookie{Name: cookieSessao, Value: token}
	pc.status("GET", "/api/estado", nil, 401)
	celular.status("GET", "/api/estado", nil, 200)
}

func TestPausaPelaAPI(t *testing.T) {
	h, login, avancar := servidorComLogin(t, false)
	pc := &aparelho{t: t, handler: h, ip: "10.0.0.1", ua: uaWindows}
	criarSenha(t, pc, login, true)
	intruso := &aparelho{t: t, handler: h, ip: "203.0.113.9", ua: uaCelular}

	for i := 1; i <= 4; i++ {
		corpo := intruso.status("POST", "/api/acesso/entrar", map[string]any{"senha": fmt.Sprintf("chute-%d-errado", i)}, 401)
		if corpo["tentativas"] != float64(5-i) || corpo["campo"] != "senha" {
			t.Fatalf("erro %d: %v", i, corpo)
		}
	}
	rec := intruso.pedir("POST", "/api/acesso/entrar", map[string]any{"senha": "quinto-chute"})
	var corpo map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &corpo)
	if rec.Code != 429 || corpo["espera"] != 900.0 || rec.Header().Get("Retry-After") != "900" {
		t.Fatalf("5º erro: %d %v", rec.Code, corpo)
	}
	// Na pausa, nem a senha certa entra; o estado já avisa quanto falta.
	intruso.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 429)
	if e := intruso.status("GET", "/api/acesso", nil, 200); e["espera"] != 900.0 {
		t.Errorf("estado durante a pausa: %v", e)
	}
	// Quem já estava conectado continua usando, e outro IP pode tentar.
	pc.status("GET", "/api/estado", nil, 200)
	(&aparelho{t: t, handler: h, ip: "10.0.0.3", ua: uaCelular}).status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 200)

	avancar(15 * time.Minute)
	intruso.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 200)
	intruso.status("GET", "/api/estado", nil, 200)
}

func TestTrocarSenhaEAparelhos(t *testing.T) {
	h, login, _ := servidorComLogin(t, false)
	pc := &aparelho{t: t, handler: h, ip: "10.0.0.1", ua: uaWindows}
	criarSenha(t, pc, login, true)
	celular := &aparelho{t: t, handler: h, ip: "10.0.0.2", ua: uaCelular}
	celular.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 200)
	tablet := &aparelho{t: t, handler: h, ip: "10.0.0.3", ua: uaCelular}
	tablet.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 200)

	lista, _ := pc.status("GET", "/api/acesso/aparelhos", nil, 200)["aparelhos"].([]any)
	if len(lista) != 3 {
		t.Fatalf("aparelhos: %v", lista)
	}
	este := lista[0].(map[string]any)
	if este["este"] != true || este["nome"] != "Windows · Edge" || este["tipo"] != "computador" || este["ultimo_uso"] == "" {
		t.Errorf("o aparelho de quem pede vem primeiro: %v", este)
	}

	// Desconectar o celular: ele cai; desconectar a si mesmo, não (para isso existe o "sair").
	idCelular := lista[1].(map[string]any)["id"].(float64)
	pc.status("DELETE", fmt.Sprintf("/api/acesso/aparelhos/%d", int64(idCelular)), nil, 200)
	celular.status("GET", "/api/estado", nil, 401)
	pc.status("DELETE", fmt.Sprintf("/api/acesso/aparelhos/%d", int64(idCelular)), nil, 404)
	pc.status("DELETE", fmt.Sprintf("/api/acesso/aparelhos/%d", int64(este["id"].(float64))), nil, 422)

	// Trocar a senha exige a atual e derruba os outros aparelhos.
	corpo := pc.status("POST", "/api/acesso/senha", map[string]any{"atual": "nao-e-essa-senha", "nova": "sol-de-outono-1", "repetir": "sol-de-outono-1"}, 401)
	if corpo["campo"] != "atual" || corpo["login"] != nil {
		t.Errorf("senha atual errada: %v", corpo)
	}
	pc.status("POST", "/api/acesso/senha", map[string]any{"atual": senhaBoa, "nova": "sol-de-outono-1", "repetir": "sol-de-outono-2"}, 422)
	pc.status("POST", "/api/acesso/senha", map[string]any{"atual": senhaBoa, "nova": "sol-de-outono-1", "repetir": "sol-de-outono-1"}, 200)
	pc.status("GET", "/api/estado", nil, 200)
	tablet.status("GET", "/api/estado", nil, 401)
	tablet.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 401)
	tablet.status("POST", "/api/acesso/entrar", map[string]any{"senha": "sol-de-outono-1"}, 200)

	// Sair de todos fecha inclusive a sessão de quem pediu.
	pc.status("POST", "/api/acesso/sair-de-todos", nil, 200)
	pc.status("GET", "/api/estado", nil, 401)
	tablet.status("GET", "/api/estado", nil, 401)
	if corpo := pc.status("GET", "/api/acesso/aparelhos", nil, 401); corpo["login"] != true {
		t.Errorf("rota da conta sem sessão: %v", corpo)
	}
}

func TestAtrasDoProxy(t *testing.T) {
	h, login, _ := servidorComLogin(t, true)
	https := map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-For": "198.51.100.7, 10.1.1.1"}
	pc := &aparelho{t: t, handler: h, ip: "10.9.9.9", ua: uaWindows, cabecalhos: https}
	criarSenha(t, pc, login, false)
	if !pc.cookie.Secure {
		t.Error("atrás de um proxy HTTPS o cookie devia ser Secure")
	}

	// O IP que conta é o último do X-Forwarded-For (o que o proxy acrescentou), não o RemoteAddr.
	mesmoProxy := func(xff string) *aparelho {
		return &aparelho{t: t, handler: h, ip: "10.9.9.9", ua: uaCelular, cabecalhos: map[string]string{"X-Forwarded-For": xff}}
	}
	for range 5 {
		mesmoProxy("1.1.1.1, 192.0.2.50").pedir("POST", "/api/acesso/entrar", map[string]any{"senha": "chute-errado"})
	}
	mesmoProxy("192.0.2.50").status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 429)
	mesmoProxy("192.0.2.50, 192.0.2.51").status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 200)

	// Sem ATRAS_DE_PROXY, os cabeçalhos X-Forwarded-* não valem nada.
	h2, login2, _ := servidorComLogin(t, false)
	direto := &aparelho{t: t, handler: h2, ip: "10.9.9.9", ua: uaWindows, cabecalhos: https}
	criarSenha(t, direto, login2, false)
	if direto.cookie.Secure {
		t.Error("sem ATRAS_DE_PROXY, X-Forwarded-Proto não pode ligar o Secure")
	}
}

// TestSemLoginNoComputador: LOGIN=nao, ou auto num HOST de loopback, abre o app direto, como antes.
func TestSemLoginNoComputador(t *testing.T) {
	for _, modo := range []string{"nao", "auto"} {
		t.Run(modo, func(t *testing.T) {
			valendo, err := acesso.LoginValendo(modo, acesso.Exposto("127.0.0.1", false))
			if err != nil || valendo {
				t.Fatalf("LOGIN=%s no 127.0.0.1: %v, %v", modo, valendo, err)
			}
			banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { banco.Fechar() })
			login, err := acesso.Novo(banco, valendo)
			if err != nil {
				t.Fatal(err)
			}
			pc := &aparelho{t: t, handler: ComLogin(Novo(banco, iaFalsa{}, nil), login, false), ip: "127.0.0.1", ua: uaWindows}
			pc.status("GET", "/api/estado", nil, 200)
			pc.status("POST", "/api/aprender", map[string]string{"assunto": "dns"}, 200)
			if e := pc.status("GET", "/api/acesso", nil, 200); e["login_ativo"] != false {
				t.Errorf("estado: %v", e)
			}
			pc.status("GET", "/api/acesso/aparelhos", nil, 409)
			pc.status("POST", "/api/acesso/entrar", map[string]any{"senha": senhaBoa}, 409)
		})
	}
}
