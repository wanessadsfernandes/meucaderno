# meu caderno

App pessoal para estudar TI um pouco por dia: idiomas (principalmente inglês) e habilidades técnicas como redes, Linux, SQL e programação. Usa revisão espaçada no estilo Anki, com aulas, perguntas e correções escritas pelo Claude.

Roda no seu computador, sem login e sem nuvem; se for para a internet, passa a pedir uma senha (veja [Login e uso online](#login-e-uso-online)). A revisão funciona offline; só as partes de IA precisam de internet.

## Funcionalidades

- **Revisão do dia:** cards vencidos, cards novos das aulas e perguntas novas que a IA escreve sobre o que você já estudou.
- **Revisão escolhida:** na lateral, "Escolher o que revisar" marca tópicos ou áreas inteiras (só inglês, por exemplo) e revisa os que vencem hoje, os que você mais erra ou todos, até 30 cards por vez. A revisão do dia continua igual.
- **Nível por tópico (1 a 5):** as perguntas acompanham o nível e mudam de formato conforme ele sobe.
- **Assunto novo:** a IA escreve uma aula curta (2 a 3 minutos de leitura) e as primeiras perguntas.
- **Trilhas:** a partir de um objetivo, a IA sugere uma sequência de tópicos e prepara cada um em segundo plano.
- **Chat ao lado do card:** tire dúvidas sem sair da revisão. Cada pergunta vira 3 cards para o dia seguinte, que você pode editar ou desfazer.
- **Teoria durante a revisão:** nos níveis 1 e 2, a aula do tópico abre ao lado do card.
- **Cards de um material:** a partir de um texto, PDF, TXT, Markdown ou foto de uma página, a IA cria de 5 a 30 cards usando só o conteúdo enviado.
- **Desempenho:** taxa de acerto, dias seguidos, previsão dos próximos 7 dias e nível de cada tópico.
- **Login para uso online:** uma senha só, pedida quando o app roda fora do seu computador.

## Como a revisão funciona

### Níveis

| Nível | O que se pede | Formato do card |
|:---:|---|---|
| 1 | Lembrar o conceito | virar o card ou múltipla escolha |
| 2 | Explicar com suas palavras | virar o card ou múltipla escolha |
| 3 | Aplicar na prática | resposta escrita, corrigida pela IA |
| 4 | Comparar e achar erros | resposta escrita, corrigida pela IA |
| 5 | Resolver casos reais | resposta escrita, corrigida pela IA |

- O tópico sobe quando você acerta 4 das últimas 5 perguntas do nível atual e desce quando erra 3 de 5. Só a primeira resposta de cada card no dia conta.
- A partir do nível 3, a teoria fica fechada durante a revisão: a resposta tem que sair da memória.
- A partir do nível 4, o tópico conta como dominado: sai da lista principal, mas continua na revisão.

### Quando um card volta

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Aprendendo: card novo
    Aprendendo --> Aprendendo: Errei (1 min) / Bom (10 min)
    Aprendendo --> Formado: 2º Bom seguido / Fácil
    Formado --> Formado: acertou (intervalo em dias, FSRS)
    Formado --> Reaprendendo: Errei (5 min)
    Reaprendendo --> Formado: Bom
```

- **Aprendizagem, em minutos e na mesma sessão:**
  - Errei volta em 1 minuto. Num card que já estava formado, volta em 5.
  - Bom volta em 10 minutos, ou em 5 ou 3 se você já errou o card hoje.
  - Fácil forma o card na hora.
- **Depois de formado, em dias:** os intervalos vêm do [FSRS](https://github.com/open-spaced-repetition/go-fsrs), o algoritmo do Anki moderno. O quanto cada acerto aumenta o intervalo depende de todo o histórico do card.
- **A fila do dia tem fim:**
  - A 4ª resposta do mesmo card no dia sempre manda ele para outro dia.
  - As perguntas novas da IA são no máximo 4 por dia, uma por tópico, e só em tópicos que você ainda não praticou hoje.
  - Cada tópico ganha pergunta nova conforme o acerto nas últimas 10 respostas: abaixo de 60%, no dia seguinte; abaixo de 85%, em 3 dias; acima disso, em 7.
- **Limite de novos:** os cards de aulas e trilhas respeitam `NOVOS_POR_DIA`; o que passar entra nos dias seguintes. Os cards do chat entram no dia seguinte e os de material na data escolhida (hoje ou amanhã), os dois fora desse limite.
- **Revisão escolhida:** só entram cards já estudados dos tópicos marcados, no máximo 30: os que vencem hoje (por vencimento), os que você mais erra (com alguma resposta Errei ou Difícil; mais dias com erro primeiro) ou todos, embaralhados. Cards novos ficam de fora, então o limite de novos não muda, e as respostas contam como na revisão do dia (agenda do card, nível do tópico e dias seguidos).

## Como rodar

Requisitos: [Go 1.27+](https://go.dev/dl/), [Node 20+](https://nodejs.org/) e uma [chave da API da Anthropic](https://console.anthropic.com/settings/keys).

**Windows:** dê dois cliques em `iniciar.bat`. Ele faz quatro coisas:

1. Instala as dependências do frontend (só na primeira vez).
2. Gera o frontend.
3. Compila o `meu-caderno.exe`.
4. Abre http://localhost:8000.

**Linux ou macOS:**

```bash
npm --prefix frontend install       # só na primeira vez
npm --prefix frontend run build     # o Go embute frontend/dist no executável
go build -o meu-caderno .
./meu-caderno
```

Na primeira execução, o app cria o `.env` a partir do `.env.example`. Coloque sua chave em `ANTHROPIC_API_KEY` e abra o app de novo. Sem a chave, a revisão funciona normalmente; só as partes de IA ficam paradas.

### Com Docker

Só precisa do [Docker](https://www.docker.com/) e de um `.env` com a sua chave (copie o `.env.example`).

```bash
docker compose up -d --build        # gera a imagem e sobe em segundo plano
```

Abra http://localhost:8000. O container volta sozinho quando o Docker inicia, até você rodar `docker compose down`.

- **Dados:** o banco fica no volume `dados` (`/data/estudos.db` dentro do container) e sobrevive a `down`, rebuild e atualização. Só `docker compose down -v` apaga.
- **Turso:** com `TURSO_URL` e `TURSO_TOKEN` no `.env`, o container usa o banco do Turso, o mesmo do Render. Aí o volume fica parado (os comandos de backup abaixo não valem; o backup é `turso db export estudos`), e o app precisa de internet para abrir.
- **Fuso:** o "dia" de estudo segue `TZ=America/Sao_Paulo`, definido no `compose.yaml`. Troque se morar em outro fuso.
- **Acesso:** a porta fica presa a `127.0.0.1`, então só este computador abre o app. Dentro do container o `HOST` é `0.0.0.0`, por isso o login vale: o código do primeiro acesso aparece em `docker compose logs`. Para usar sem senha só neste computador, descomente `LOGIN: nao` no `compose.yaml`.

Comandos do dia a dia:

```bash
docker compose logs -f                                  # ver o que o app está fazendo
docker compose up -d --build                            # atualizar depois de mudar o código
docker compose cp caderno:/data/estudos.db backup.db    # backup (com o app parado: docker compose stop)
```

Para levar o progresso que você já tem no `estudos.db` local, feche o `meu-caderno.exe` antes e rode:

```bash
docker compose up --no-start
docker compose cp estudos.db caderno:/data/estudos.db
docker compose start
```

### No Render, com o banco no Turso

O plano gratuito do Render não guarda arquivos entre um deploy e outro, então lá o banco fica no [Turso](https://turso.tech), que é SQLite na nuvem: o código é o mesmo, só muda a conexão.

1. **Banco:** crie a conta no Turso e instale o CLI (no Windows, dentro do WSL). Para começar com o progresso que você já tem, pare o app e importe o arquivo (o nome do banco vem do nome do arquivo):

   ```bash
   turso db import estudos.db
   turso db show estudos --url        # TURSO_URL
   turso db tokens create estudos     # TURSO_TOKEN
   ```

   Para começar do zero, `turso db create estudos` no lugar do import.
2. **Serviço:** no Render, **New → Blueprint** e escolha este repositório. O `render.yaml` cria o serviço em Docker e pede `TURSO_URL`, `TURSO_TOKEN` e `ANTHROPIC_API_KEY`.
3. **Primeiro acesso:** o código para criar a senha aparece nos logs do serviço (veja [Login e uso online](#login-e-uso-online)).

No plano gratuito o serviço dorme depois de 15 minutos sem uso e leva cerca de um minuto para acordar. Os dados não se perdem, porque ficam no Turso.

## Desenvolvimento

```bat
iniciar.bat -dev
```

Sobe a API (`:8000`) e o Vite (`:5173`) com recarga automática do frontend. Abra http://localhost:5173. Depois de mudar código Go, pare e rode de novo, ou use `go run . -dev`, que precisa do `frontend/dist` gerado ao menos uma vez. Use `-sem-navegador` para não abrir o navegador sozinho.

```bash
go test ./backend/...               # testes do backend (IA falsa e banco temporário: não chamam a API)
npm --prefix frontend run lint      # lint do frontend
```

## Configuração (`.env`)

| Variável | Padrão | Para quê |
|---|---|---|
| `ANTHROPIC_API_KEY` | (obrigatória) | Chave da API da Anthropic |
| `MODELO` | `claude-opus-5-5` | Aulas, perguntas novas e chat |
| `MODELO_CORRECAO` | igual a `MODELO` | Correção das respostas escritas (pode ser um modelo mais barato, como `claude-haiku-5-5`) |
| `NOVOS_POR_DIA` | `30` | Cards novos de aulas e trilhas por dia |
| `BANCO` | `estudos.db` | Arquivo do banco SQLite |
| `TURSO_URL` / `TURSO_TOKEN` | (vazios) | Endereço (`libsql://...`) e token de um banco no Turso, que passa a valer no lugar do arquivo |
| `HOST` / `PORTA` | `127.0.0.1` / `8000` | Endereço do servidor (`0.0.0.0` dentro de um container) |
| `LOGIN` | `auto` | Quando o app pede senha: `auto` se o `HOST` não for `127.0.0.1`/`localhost` ou se `ATRAS_DE_PROXY` estiver ligado, `sim` sempre, `nao` nunca |
| `ATRAS_DE_PROXY` | desligado | `1` atrás de um proxy HTTPS (Render, túnel): o IP de quem acessa e o HTTPS vêm dos cabeçalhos `X-Forwarded-*`, e o `LOGIN=auto` passa a pedir senha |
| `REDEFINIR_SENHA` | desligado | `1` apaga a senha e desconecta todos os aparelhos ao subir; tire depois de criar a senha nova |

Uma variável que já existe no ambiente vence o `.env`.

## Login e uso online

No computador (`HOST=127.0.0.1`), o app abre direto, sem senha. Fora dele, num deploy no Render ou num container, o login vale com o `LOGIN=auto` padrão: uma conta só, com uma senha, sem e-mail nem cadastro.

1. **Primeiro acesso:** sem senha criada, o servidor escreve no log uma linha com o **código de acesso** (algo como `LUA-4821-ROSA`). Abra o app, digite o código e crie a senha. Só quem vê o log cria a senha, e o código deixa de valer depois disso.
2. **No Render:** defina `ATRAS_DE_PROXY=1`. Assim o app vê o IP de quem acessa (a pausa por tentativas erradas vale por IP) e marca o cookie como seguro no HTTPS.
3. **Esqueceu a senha:** defina `REDEFINIR_SENHA=1` e reinicie. A senha e as sessões são apagadas e sai um código novo no log. Crie a senha nova e **tire a variável**: enquanto ela existir, a senha some a cada reinício.

- A senha fica guardada só como hash (bcrypt) e precisa ter pelo menos 10 caracteres.
- "Lembrar deste aparelho" mantém a sessão por 30 dias. Sem marcar, ela acaba quando o navegador fecha (ou em 1 dia).
- Depois de 5 senhas erradas seguidas, o login daquele IP pausa por 15 minutos. Quem já estava conectado continua usando.
- O menu da conta, no canto da barra, troca a senha (os outros aparelhos saem), lista os aparelhos conectados, desconecta um deles e sai.
- Os arquivos da página abrem sem login; os dados (`/api`) não.

## Arquitetura

```mermaid
flowchart LR
    UI["Frontend<br/>React + Vite"] -- "JSON em /api" --> API["backend/api<br/>rotas HTTP"]
    API --> E["backend/estudo<br/>regras, FSRS, banco"]
    API --> IA["backend/ia<br/>pedidos ao Claude"]
    E --> DB[("SQLite<br/>estudos.db")]
    IA --> C["API da Anthropic"]
```

- **Todas as regras de negócio ficam no backend.** O frontend só mostra o que recebe pronto no JSON: se a teoria está liberada, se a alternativa está certa, quando o card volta, em que lista o tópico aparece. Mudar uma regra é mudar só o Go.
- **Executável único.** O build do React vai dentro do binário com `//go:embed`.
- **SQLite em Go puro** ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)), sem compilador C. Modo WAL e transações `IMMEDIATE` evitam o erro "database is locked".
- **Saídas estruturadas.** Cada pedido à IA envia um JSON Schema gerado das structs Go, e a resposta chega pronta para decodificar.
- **Chamadas à IA fora das transações.** Elas podem levar dezenas de segundos sem travar o banco.
- **Servidor local protegido.** Por padrão, ele escuta só em `127.0.0.1`, e recusa pedidos que alteram dados quando vêm de outros sites abertos no navegador. Fora do computador, pede login.

```
main.go               inicia o app: .env, banco, servidor, Vite no modo -dev, navegador
backend/
  config/             lê o .env e as variáveis de ambiente
  acesso/             login de conta única: senha (bcrypt), sessões dos aparelhos, pausa por tentativas erradas
  estudo/             banco, regras (regras.go), agendamento FSRS (agenda.go), sessão do dia, estado, desempenho
  ia/                 prompts e pedidos ao Claude: aulas, trilhas, perguntas, correção, chat, material
  api/                rotas HTTP, um arquivo por assunto (topicos, trilhas, sessao, chat, conversas, material, acesso…)
frontend/src/
  App.jsx             os três painéis: conteúdos, centro e chat
  api.js              chamadas ao backend
  components/         uma tela ou peça por arquivo (Sessao, Ficha, Teoria, Chat, Desempenho…)
  styles/app.css      estilos
iniciar.bat           gera o frontend, compila e roda
Dockerfile            imagem em 3 etapas: frontend (Node), executável (Go) e imagem final mínima
compose.yaml          sobe o container com o volume dos dados
```

Bibliotecas principais: [anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go), [go-fsrs](https://github.com/open-spaced-repetition/go-fsrs), [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), React 19, Vite e [lucide-react](https://lucide.dev).

## Dados

Todo o progresso fica no `estudos.db`, na pasta onde o app roda. Para fazer backup, copie esse arquivo com o app fechado. Com o banco no Turso, o backup é `turso db export estudos`.

Rodando no computador, só os pedidos à IA saem dele, com o texto necessário para cada tarefa: o assunto, a pergunta e a sua resposta, a conversa do chat ou o material enviado. O arquivo de material não fica guardado (só os cards gerados). Com o banco no Turso, os dados ficam também lá.

## Histórico

O repositório começou como Gabarito AI, um gerador de gabaritos de provas a partir de PDFs (Python + React). Essa versão está na tag [`v1-gabarito`](../../tree/v1-gabarito).
