//	go build -o meu-caderno.exe .   gera um executável único (com o frontend dentro)
//	meu-caderno.exe                 uso diário: abre http://localhost:8000
//	go run . -dev                   desenvolvimento: API aqui + Vite com recarga automática (:5173)
//	-sem-navegador                  não abre o navegador sozinho
//
// Antes do build, gere o frontend: npm --prefix frontend run build (o iniciar.bat faz isso).
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"meucaderno/backend/acesso"
	"meucaderno/backend/api"
	"meucaderno/backend/config"
	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// Põe frontend/dist dentro do executável. Não remova: sem esta linha toda página responde 404.
//
//go:embed all:frontend/dist
var arquivos embed.FS

func main() {
	dev := flag.Bool("dev", false, "modo desenvolvimento: sobe também o Vite (npm run dev) na porta 5173")
	semNavegador := flag.Bool("sem-navegador", false, "não abre o navegador")
	flag.Parse()

	if err := rodar(*dev, !*semNavegador); err != nil {
		log.Fatal(err)
	}
}

func rodar(dev, abrir bool) error {
	if err := prepararEnv(".env", ".env.example"); err != nil {
		return err
	}
	cfg := config.Ler()

	banco, err := abrirBanco(cfg)
	if err != nil {
		return fmt.Errorf("abrindo o banco %s: %w", cfg.Banco, err)
	}
	defer banco.Fechar()

	var frontend fs.FS
	if !dev {
		if frontend, err = fs.Sub(arquivos, "frontend/dist"); err != nil {
			return err
		}
	}
	login, err := prepararLogin(cfg, banco)
	if err != nil {
		return err
	}
	handler := api.ComLogin(api.Novo(banco, ia.Novo(cfg.Modelo, cfg.ModeloCorrecao), frontend), login, cfg.AtrasDeProxy)

	endereco := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Porta))
	ouvinte, err := net.Listen("tcp", endereco)
	if err != nil {
		return fmt.Errorf("não deu para usar %s (o app já está aberto em outra janela?): %w", endereco, err)
	}

	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}

	erroServidor := make(chan error, 1)
	go func() { erroServidor <- srv.Serve(ouvinte) }()

	// SIGTERM: o "docker stop" pede para parar com ele.
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	url := "http://localhost:" + strconv.Itoa(cfg.Porta)
	if dev {
		vite, err := iniciarVite()
		if err != nil {
			return err
		}
		defer encerrarArvore(vite)
		url = "http://localhost:5173"
		esperarNoAr(ctx, url, 30*time.Second)
	}
	fmt.Printf("\nmeu caderno rodando em %s  (Ctrl+C para parar)\n\n", url)
	if abrir {
		abrirNavegador(url)
	}

	select {
	case <-ctx.Done():
		fmt.Println("\nParando...")
	case err := <-erroServidor:
		return err
	}

	desligar, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := srv.Shutdown(desligar); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// prepararLogin decide se o login vale e, no primeiro acesso, escreve o código no log.
// abrirBanco usa o Turso quando há TURSO_URL e o arquivo do BANCO nos outros casos.
func abrirBanco(cfg config.Config) (*estudo.Banco, error) {
	if cfg.TursoURL != "" {
		return estudo.AbrirTurso(cfg.TursoURL, cfg.TokenTurso, cfg.NovosPorDia)
	}
	if strings.HasPrefix(cfg.Banco, "libsql://") {
		return nil, errors.New("o endereço do Turso vai em TURSO_URL; BANCO é só o arquivo local")
	}
	return estudo.Abrir(cfg.Banco, cfg.NovosPorDia)
}

func prepararLogin(cfg config.Config, banco *estudo.Banco) (*acesso.Acesso, error) {
	exposto := acesso.Exposto(cfg.Host, cfg.AtrasDeProxy)
	valendo, err := acesso.LoginValendo(cfg.Login, exposto)
	if err != nil {
		return nil, err
	}
	if !valendo && exposto {
		log.Printf("Aviso: login desligado (LOGIN=%s) com o app exposto (HOST=%s, ATRAS_DE_PROXY=%t): quem alcançar este endereço abre o caderno sem senha.", cfg.Login, cfg.Host, cfg.AtrasDeProxy)
	}
	if cfg.RedefinirSenha {
		if err := acesso.Redefinir(banco); err != nil {
			return nil, fmt.Errorf("redefinindo a senha: %w", err)
		}
		alerta := strings.Repeat("!", 72)
		log.Print(alerta)
		log.Print("REDEFINIR_SENHA=1: apaguei a senha e desconectei todos os aparelhos.")
		log.Print("TIRE REDEFINIR_SENHA DO AMBIENTE depois de criar a senha nova: enquanto ela estiver lá, a senha some a cada reinício.")
		log.Print(alerta)
	}
	login, err := acesso.Novo(banco, valendo)
	if err != nil {
		return nil, err
	}
	if codigo := login.Codigo(); codigo != "" {
		log.Printf("Primeiro acesso: abra o app e crie a senha com o código de acesso %s (vale até a senha ser criada).", codigo)
	}
	return login, nil
}

func prepararEnv(caminho, exemplo string) error {
	if _, err := os.Stat(caminho); errors.Is(err, fs.ErrNotExist) {
		if err := copiar(exemplo, caminho); err == nil {
			fmt.Printf("Criei %s. Coloque sua chave em ANTHROPIC_API_KEY para a IA funcionar.\n", caminho)
		}
	}
	if err := config.CarregarEnv(caminho); err != nil {
		return fmt.Errorf("lendo %s: %w", caminho, err)
	}
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		fmt.Printf("Aviso: ANTHROPIC_API_KEY está vazia em %s; a revisão funciona, mas a IA não vai responder.\n", caminho)
	}
	return nil
}

func copiar(de, para string) error {
	origem, err := os.Open(de)
	if err != nil {
		return err
	}
	defer origem.Close()
	destino, err := os.Create(para)
	if err != nil {
		return err
	}
	if _, err := io.Copy(destino, origem); err != nil {
		destino.Close()
		return err
	}
	return destino.Close()
}

func iniciarVite() (*exec.Cmd, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "npm", "run", "dev", "--", "--strictPort")
	} else {
		cmd = exec.Command("npm", "run", "dev", "--", "--strictPort")
	}
	cmd.Dir = "frontend"
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("não consegui rodar o npm (o Node.js está instalado?): %w", err)
	}
	return cmd, nil
}

func encerrarArvore(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F").Run()
	} else {
		_ = cmd.Process.Signal(os.Interrupt)
	}
	_ = cmd.Wait()
}

func esperarNoAr(ctx context.Context, url string, prazo time.Duration) {
	limite := time.Now().Add(prazo)
	for time.Now().Before(limite) && ctx.Err() == nil {
		if resp, err := http.Get(url); err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func abrirNavegador(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start() // se não abrir, a URL já está impressa no terminal
}
