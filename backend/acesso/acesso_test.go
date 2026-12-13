package acesso

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"meucaderno/backend/estudo"
)

// relogioFixo para o pacote num instante que o teste avança à mão (sem sleep).
func relogioFixo(t *testing.T) (avancar func(time.Duration)) {
	t.Helper()
	instante := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	t.Cleanup(FixarRelogio(func() time.Time { return instante }))
	return func(d time.Duration) { instante = instante.Add(d) }
}

func novoAcesso(t *testing.T, ativo bool) (*Acesso, *estudo.Banco) {
	t.Helper()
	banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banco.Fechar() })
	a, err := Novo(banco, ativo)
	if err != nil {
		t.Fatal(err)
	}
	return a, banco
}

// recusa confere que err é uma Recusa com o motivo esperado.
func recusa(t *testing.T, err error, quer Motivo) *Recusa {
	t.Helper()
	var r *Recusa
	if !errors.As(err, &r) || r.Motivo != quer {
		t.Fatalf("queria recusa %d, veio %v", quer, err)
	}
	return r
}

func TestLoginValendo(t *testing.T) {
	casos := []struct {
		modo    string
		exposto bool
		quer    bool
	}{
		{"auto", false, false},
		{"auto", true, true},
		{"sim", false, true},
		{"nao", true, false},
		{"Não", true, false},
	}
	for _, c := range casos {
		if valendo, err := LoginValendo(c.modo, c.exposto); err != nil || valendo != c.quer {
			t.Errorf("LOGIN=%s exposto=%v: %v, %v; queria %v", c.modo, c.exposto, valendo, err, c.quer)
		}
	}
	if _, err := LoginValendo("talvez", false); err == nil {
		t.Error("LOGIN inválido devia impedir o app de subir")
	}
}

func TestExposto(t *testing.T) {
	casos := []struct {
		host  string
		proxy bool
		quer  bool
	}{
		{"127.0.0.1", false, false},
		{"localhost", false, false},
		{"::1", false, false},
		{"0.0.0.0", false, true},
		{"192.168.0.10", false, true},
		{"127.0.0.1", true, true}, // túnel ou proxy na frente de um HOST local
	}
	for _, c := range casos {
		if got := Exposto(c.host, c.proxy); got != c.quer {
			t.Errorf("HOST=%s ATRAS_DE_PROXY=%v: %v, queria %v", c.host, c.proxy, got, c.quer)
		}
	}
}

func TestRegrasDaSenha(t *testing.T) {
	casos := []struct {
		nome, senha, repetir string
		valida               bool
	}{
		{"curta", "abc123", "abc123", false},
		{"diferentes", "lua-cheia-no-mar", "lua-cheia-no-ma", false},
		{"comum, sem olhar maiúsculas", "QwertyUiop", "QwertyUiop", false},
		{"passa de 72 bytes", strings.Repeat("ç", 40), strings.Repeat("ç", 40), false},
		{"acento conta como um caractere", "maçã-é-açaí", "maçã-é-açaí", true},
		{"boa", "lua-cheia-no-mar", "lua-cheia-no-mar", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := conferirSenha(c.senha, c.repetir, "senha")
			if c.valida != (err == nil) {
				t.Fatalf("erro %v", err)
			}
			if err != nil && recusa(t, err, Invalido).Campo != "senha" {
				t.Error("a recusa devia apontar o campo")
			}
		})
	}
}

func TestCodigoDeAcesso(t *testing.T) {
	vistas := map[string]bool{}
	for _, p := range palavras {
		vistas[p] = true
	}
	if len(vistas) != 64 {
		t.Errorf("%d palavras diferentes; o comentário promete 64", len(vistas))
	}
	codigo := novoCodigo()
	if !regexp.MustCompile(`^[A-Z]+-\d{4}-[A-Z]+$`).MatchString(codigo) {
		t.Fatalf("formato errado: %q", codigo)
	}
	digitado := strings.ToLower(strings.ReplaceAll(codigo, "-", " "))
	if !codigoConfere(digitado, codigo) || codigoConfere("LUA-0000-SOL", "LUA-0001-SOL") || codigoConfere("", "") {
		t.Error("comparação do código errada")
	}
}

func TestDescreverAparelho(t *testing.T) {
	casos := []struct{ ua, nome, tipo string }{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0", "Windows · Edge", "computador"},
		{"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36", "Android · Chrome", "celular"},
		{"Mozilla/5.0 (Linux; Android 13; SM-X200) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36", "Android · Chrome", "tablet"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1", "iPhone · Safari", "celular"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 14.7; rv:133.0) Gecko/20100101 Firefox/133.0", "Mac · Firefox", "computador"},
		{"curl/8.9.1", "Aparelho desconhecido", "computador"},
	}
	for _, c := range casos {
		if nome, tipo := descreverAparelho(c.ua); nome != c.nome || tipo != c.tipo {
			t.Errorf("%q: %q/%q; queria %q/%q", c.ua, nome, tipo, c.nome, c.tipo)
		}
	}
}

func TestPausaDepoisDeCincoErros(t *testing.T) {
	avancar := relogioFixo(t)
	tent := tentativas{porIP: map[string]*erros{}}
	for i := 1; i <= 4; i++ {
		if restam := tent.errou("1.1.1.1"); restam != 5-i {
			t.Fatalf("erro %d: restam %d", i, restam)
		}
	}
	if tent.errou("1.1.1.1") != 0 || tent.espera("1.1.1.1") != 15*time.Minute {
		t.Fatal("o 5º erro devia começar a pausa de 15 minutos")
	}
	if tent.espera("2.2.2.2") != 0 {
		t.Error("a pausa é só do IP que errou")
	}
	avancar(15*time.Minute - time.Second)
	if tent.espera("1.1.1.1") != time.Second {
		t.Error("a pausa devia faltar 1 s")
	}
	avancar(time.Second)
	if tent.espera("1.1.1.1") != 0 || tent.errou("1.1.1.1") != 4 {
		t.Error("depois da pausa a contagem recomeça")
	}
	tent.acertou("1.1.1.1")
	if tent.errou("1.1.1.1") != 4 {
		t.Error("acertar zera os erros")
	}
	avancar(16 * time.Minute)
	if tent.errou("1.1.1.1") != 4 {
		t.Error("erros de mais de 15 minutos atrás não contam como seguidos")
	}
}

func TestPrimeiroAcessoEEntrar(t *testing.T) {
	avancar := relogioFixo(t)
	a, banco := novoAcesso(t, true)
	codigo := a.Codigo()
	if codigo == "" {
		t.Fatal("sem senha, o login valendo devia gerar o código de acesso")
	}
	pc := Navegador{IP: "10.0.0.1", UserAgent: "Mozilla/5.0 (Windows NT 10.0) Chrome/131.0 Safari/537.36 Edg/131.0"}

	recusa(t, func() error { _, err := a.Entrar(pc, "qualquer coisa"); return err }(), Conflito)
	r := recusa(t, func() error {
		_, err := a.Criar(pc, "LUA-0000-SOL", "lua-cheia-no-mar", "lua-cheia-no-mar")
		return err
	}(), Incorreto)
	if r.Campo != "codigo" || r.Restam != 4 {
		t.Errorf("código errado: %+v", r)
	}
	recusa(t, func() error { _, err := a.Criar(pc, codigo, "1234567890", "1234567890"); return err }(), Invalido)

	pc.Lembrar = true
	entrada, err := a.Criar(pc, codigo, "lua-cheia-no-mar", "lua-cheia-no-mar")
	if err != nil || entrada.Validade != 30*24*time.Hour || len(entrada.Token) < 40 {
		t.Fatalf("criar: %+v, %v", entrada, err)
	}
	if a.Codigo() != "" {
		t.Error("o código só vale até a senha ser criada")
	}
	recusa(t, func() error { _, err := a.Criar(pc, codigo, "outra-senha-boa", "outra-senha-boa"); return err }(), Conflito)
	if s, _ := a.Sessao(entrada.Token); s == nil {
		t.Fatal("a sessão criada com a senha devia valer")
	}
	if e, _ := a.Estado(entrada.Token, pc.IP); !e.LoginAtivo || !e.SenhaCriada || !e.Logado || e.RegrasSenha != nil {
		t.Errorf("estado logado: %+v", e)
	}

	// Sem "lembrar": cookie de sessão e 1 dia no servidor.
	celular := Navegador{IP: "10.0.0.2", UserAgent: "Mozilla/5.0 (Linux; Android 14) Chrome/131.0 Mobile Safari/537.36"}
	recusa(t, func() error { _, err := a.Entrar(celular, "senha errada!"); return err }(), Incorreto)
	curta, err := a.Entrar(celular, "lua-cheia-no-mar")
	if err != nil || curta.Validade != 0 {
		t.Fatalf("entrar: %+v, %v", curta, err)
	}
	s, _ := a.Sessao(entrada.Token)
	lista, err := a.Aparelhos(s)
	if err != nil || len(lista) != 2 || !lista[0].Este || lista[0].Nome != "Windows · Edge" || lista[1].Tipo != "celular" {
		t.Fatalf("aparelhos: %+v, %v", lista, err)
	}

	avancar(24 * time.Hour)
	if s, _ := a.Sessao(curta.Token); s != nil {
		t.Error("sem lembrar, a sessão acaba em 1 dia")
	}
	avancar(29*24*time.Hour - time.Minute)
	if s, _ := a.Sessao(entrada.Token); s == nil {
		t.Error("com lembrar, a sessão vale 30 dias")
	}
	avancar(time.Minute)
	if s, _ := a.Sessao(entrada.Token); s != nil {
		t.Error("com lembrar, a sessão acaba em 30 dias")
	}

	// REDEFINIR_SENHA: apaga a senha e as sessões; ao subir de novo sai um código novo.
	if err := Redefinir(banco); err != nil {
		t.Fatal(err)
	}
	if b, err := Novo(banco, true); err != nil || b.Codigo() == "" {
		t.Fatalf("depois de redefinir devia sair um código novo: %v", err)
	}
}

func TestLoginDesligado(t *testing.T) {
	a, _ := novoAcesso(t, false)
	if a.Codigo() != "" {
		t.Error("sem login, não há código de acesso")
	}
	if e, err := a.Estado("", "127.0.0.1"); err != nil || e.LoginAtivo {
		t.Errorf("estado: %+v, %v", e, err)
	}
	_, err := a.Entrar(Navegador{}, "lua-cheia-no-mar")
	if !errors.Is(err, ErrDesligado) {
		t.Errorf("entrar com o login desligado: %v", err)
	}
}
