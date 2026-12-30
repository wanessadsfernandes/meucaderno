// Package estudo tem as regras do app e o acesso ao banco: tópicos, cards, sessão do dia,
// avaliação com FSRS, nível por tópico e os números do painel de desempenho.
// Não conhece HTTP nem IA.
package estudo

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql" // driver "libsql" (Turso) em Go puro
	_ "modernc.org/sqlite"                               // driver "sqlite" em Go puro (sem cgo)
)

// ErrNaoEncontrado indica que o registro pedido não existe.
var ErrNaoEncontrado = errors.New("não encontrado")

// ErrInvalido: o pedido não faz sentido para este dado (ex.: conferir alternativa num card sem alternativas).
var ErrInvalido = errors.New("pedido inválido")

// Banco guarda a conexão e a configuração que as regras precisam.
type Banco struct {
	db          *sql.DB
	novosPorDia int
}

const esquema = `
CREATE TABLE IF NOT EXISTS areas (
    id        INTEGER PRIMARY KEY,
    nome      TEXT NOT NULL UNIQUE COLLATE NOCASE,
    slot      INTEGER NOT NULL,
    icone     TEXT NOT NULL DEFAULT 'livro',
    criado_em TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS topicos (
    id             INTEGER PRIMARY KEY,
    area_id        INTEGER NOT NULL REFERENCES areas(id),
    nome           TEXT NOT NULL COLLATE NOCASE,
    descricao      TEXT,
    status         TEXT NOT NULL DEFAULT 'fila' CHECK (status IN ('fila', 'ativo', 'pausado')),
    nivel          INTEGER NOT NULL DEFAULT 1,
    janela         TEXT NOT NULL DEFAULT '[]',
    aula           TEXT,
    ultimo_desafio TEXT,
    iniciado_em    TEXT,
    criado_em      TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (area_id, nome)
);

-- Também tem ordem (colunasNovas).
CREATE TABLE IF NOT EXISTS cards (
    id             INTEGER PRIMARY KEY,
    topico_id      INTEGER NOT NULL REFERENCES topicos(id) ON DELETE CASCADE,
    tipo           TEXT NOT NULL CHECK (tipo IN ('flash', 'multipla', 'aberta')),
    pergunta       TEXT NOT NULL,
    contexto       TEXT,
    resposta       TEXT NOT NULL,
    opcoes         TEXT,
    correta        INTEGER,
    explicacao     TEXT,
    nivel          INTEGER NOT NULL DEFAULT 1,
    origem         TEXT NOT NULL CHECK (origem IN ('aula', 'desafio', 'chat', 'manual')),
    fsrs           TEXT NOT NULL,
    due            TEXT NOT NULL,
    novo           INTEGER NOT NULL DEFAULT 1,
    apresentado_em TEXT,
    criado_em      TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cards_due ON cards (due);
CREATE INDEX IF NOT EXISTS idx_cards_topico ON cards (topico_id);

-- Cada revisão aberta que teve resposta (os tipos estão em TiposDeSessao, conferidos no Go).
-- O id é um UUID do frontend; a linha nasce com a primeira resposta.
CREATE TABLE IF NOT EXISTS sessoes_estudo (
    id          TEXT PRIMARY KEY,
    tipo        TEXT NOT NULL,
    iniciada_em TEXT NOT NULL
);

-- Também tem sessao_id, tempo_resposta_ms e teoria_consultada (colunasNovas).
CREATE TABLE IF NOT EXISTS revisoes (
    id               INTEGER PRIMARY KEY,
    card_id          INTEGER REFERENCES cards(id) ON DELETE SET NULL,
    topico_id        INTEGER NOT NULL REFERENCES topicos(id) ON DELETE CASCADE,
    nota             INTEGER NOT NULL,
    nivel            INTEGER NOT NULL,
    resposta_usuario TEXT,
    revisado_em      TEXT NOT NULL,
    dia              TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_revisoes_dia ON revisoes (dia);

CREATE TABLE IF NOT EXISTS mudancas_nivel (
    id        INTEGER PRIMARY KEY,
    topico_id INTEGER NOT NULL REFERENCES topicos(id) ON DELETE CASCADE,
    de        INTEGER NOT NULL,
    para      INTEGER NOT NULL,
    dia       TEXT NOT NULL
);

-- Histórico do chat: cada conversa tem suas falas, e cada resposta da IA guarda os cards que gerou.
CREATE TABLE IF NOT EXISTS conversas (
    id            INTEGER PRIMARY KEY,
    titulo        TEXT NOT NULL,
    topico_id     INTEGER REFERENCES topicos(id) ON DELETE SET NULL,
    criada_em     TEXT NOT NULL,
    atualizada_em TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_conversas_atualizada ON conversas (atualizada_em);

CREATE TABLE IF NOT EXISTS mensagens_chat (
    id          INTEGER PRIMARY KEY,
    conversa_id INTEGER NOT NULL REFERENCES conversas(id) ON DELETE CASCADE,
    papel       TEXT NOT NULL CHECK (papel IN ('eu', 'ia')),
    texto       TEXT NOT NULL,
    criada_em   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_mensagens_conversa ON mensagens_chat (conversa_id);

-- Apagar a conversa (e suas mensagens) não apaga os cards gerados.
CREATE TABLE IF NOT EXISTS mensagem_cards (
    mensagem_id INTEGER NOT NULL REFERENCES mensagens_chat(id) ON DELETE CASCADE,
    card_id     INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    PRIMARY KEY (mensagem_id, card_id)
);

-- Preparação para uma entrevista: uma ativa por vez. Os assuntos são tópicos comuns do caderno.
-- Também tem empresa e analise (colunasNovas; analise.go).
CREATE TABLE IF NOT EXISTS preparacoes (
    id              INTEGER PRIMARY KEY,
    vaga            TEXT NOT NULL,
    data_entrevista TEXT NOT NULL,
    descricao_vaga  TEXT NOT NULL DEFAULT '',
    ativa           INTEGER NOT NULL DEFAULT 1,
    criada_em       TEXT NOT NULL,
    encerrada_em    TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_preparacao_ativa ON preparacoes (ativa) WHERE ativa = 1;

CREATE TABLE IF NOT EXISTS preparacao_topicos (
    preparacao_id INTEGER NOT NULL REFERENCES preparacoes(id) ON DELETE CASCADE,
    topico_id     INTEGER NOT NULL REFERENCES topicos(id) ON DELETE CASCADE,
    PRIMARY KEY (preparacao_id, topico_id)
);

-- Rodada da preparação: os ids dos cards (JSON, na ordem) ficam fixos até cada um ser respondido.
CREATE TABLE IF NOT EXISTS preparacao_rodadas (
    id            INTEGER PRIMARY KEY,
    preparacao_id INTEGER NOT NULL REFERENCES preparacoes(id) ON DELETE CASCADE,
    cards         TEXT NOT NULL,
    criada_em     TEXT NOT NULL
);

-- Só o registro do material: o arquivo não fica guardado.
CREATE TABLE IF NOT EXISTS preparacao_materiais (
    id            INTEGER PRIMARY KEY,
    preparacao_id INTEGER NOT NULL REFERENCES preparacoes(id) ON DELETE CASCADE,
    nome          TEXT NOT NULL,
    tipo          TEXT NOT NULL,
    modo          TEXT NOT NULL CHECK (modo IN ('extrair', 'criar')),
    perguntas     INTEGER NOT NULL,
    criado_em     TEXT NOT NULL
);

-- Simulado de entrevista: as falas e o feedback ficam em JSON.
CREATE TABLE IF NOT EXISTS simulados (
    id            INTEGER PRIMARY KEY,
    preparacao_id INTEGER NOT NULL REFERENCES preparacoes(id) ON DELETE CASCADE,
    total         INTEGER NOT NULL,
    falas         TEXT NOT NULL DEFAULT '[]',
    feedback      TEXT,
    iniciado_em   TEXT NOT NULL,
    encerrado_em  TEXT
);

-- Login de conta única (pacote acesso): a senha só como hash bcrypt, numa linha só.
CREATE TABLE IF NOT EXISTS conta (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    senha_hash TEXT NOT NULL,
    criada_em  TEXT NOT NULL
);

-- Uma linha por aparelho conectado. O token do cookie não fica guardado, só o SHA-256 dele.
CREATE TABLE IF NOT EXISTS sessoes (
    id         INTEGER PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    aparelho   TEXT NOT NULL,
    tipo       TEXT NOT NULL CHECK (tipo IN ('computador', 'celular', 'tablet')),
    criado_em  TEXT NOT NULL,
    ultimo_uso TEXT NOT NULL,
    expira_em  TEXT NOT NULL
);
`

// Abrir conecta ao arquivo SQLite (cria se não existir) e garante que as tabelas existem.
func Abrir(caminho string, novosPorDia int) (*Banco, error) {
	// busy_timeout e WAL valem para cada conexão do pool. _txlock=immediate pega a trava de escrita
	// no início da transação, evitando "database is locked" com escritas simultâneas.
	db, err := sql.Open("sqlite", caminho+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	return preparar(db, novosPorDia)
}

// AbrirTurso conecta a um banco no Turso (url libsql://...). É SQLite também: o resto do pacote
// não muda.
func AbrirTurso(url, token string, novosPorDia int) (*Banco, error) {
	db, err := sql.Open("libsql", url+"?authToken="+token)
	if err != nil {
		return nil, err
	}
	return preparar(db, novosPorDia)
}

// colunasNovas vieram depois da primeira versão: quem abre um banco antigo ganha a coluna.
var colunasNovas = []struct{ tabela, coluna, definicao string }{
	{"revisoes", "sessao_id", "TEXT REFERENCES sessoes_estudo(id) ON DELETE SET NULL"},
	{"revisoes", "tempo_resposta_ms", "INTEGER"},
	{"revisoes", "teoria_consultada", "INTEGER"},          // 0 ou 1; nulo nas revisões de antes da coluna
	{"cards", "ordem", "TEXT"},                            // embaralhar.go
	{"cards", "entrevista", "INTEGER NOT NULL DEFAULT 0"}, // pergunta no estilo de entrevista
	{"preparacoes", "empresa", "TEXT NOT NULL DEFAULT ''"},
	{"preparacoes", "analise", "TEXT NOT NULL DEFAULT ''"}, // JSON da AnalisePreparacao; vazio se encerrada antes dela
}

// preparar cria as tabelas e confere que as chaves estrangeiras valem: as exclusões em cascata
// (tópico leva os cards, conversa leva as mensagens) dependem delas.
func preparar(db *sql.DB, novosPorDia int) (*Banco, error) {
	b := &Banco{db: db, novosPorDia: novosPorDia}
	criar := func(tx *sql.Tx) error {
		if _, err := tx.Exec(esquema); err != nil {
			return err
		}
		for _, c := range colunasNovas {
			var existe bool
			err := tx.QueryRow("SELECT COUNT(*) > 0 FROM pragma_table_info(?) WHERE name = ?", c.tabela, c.coluna).Scan(&existe)
			if err != nil {
				return err
			}
			if !existe {
				if _, err := tx.Exec("ALTER TABLE " + c.tabela + " ADD COLUMN " + c.coluna + " " + c.definicao); err != nil {
					return err
				}
			}
		}
		var ligadas bool
		if err := tx.QueryRow("PRAGMA foreign_keys").Scan(&ligadas); err != nil {
			return err
		}
		if !ligadas {
			return errors.New("o banco não está aplicando as chaves estrangeiras")
		}
		return nil
	}
	// Dois apps abrindo o mesmo banco do Turso juntos podem colidir ao criar uma coluna: na segunda
	// tentativa ela já existe.
	var err error
	for range 2 {
		if err = b.Transacao(criar); err == nil {
			break
		}
	}
	if err == nil {
		err = b.tirarCheckDoTipoDeSessao()
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return b, nil
}

// tirarCheckDoTipoDeSessao recria sessoes_estudo sem o CHECK da primeira versão, que não deixava
// entrar tipos novos. O DROP anula o sessao_id das revisões (ON DELETE SET NULL), então ele é
// guardado antes e devolvido depois: funciona com as chaves estrangeiras ligadas ou não.
func (b *Banco) tirarCheckDoTipoDeSessao() error {
	return b.Transacao(func(tx *sql.Tx) error {
		var definicao string
		err := tx.QueryRow("SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'sessoes_estudo'").Scan(&definicao)
		if err != nil || !strings.Contains(definicao, "CHECK") {
			return err
		}
		for _, comando := range []string{
			"CREATE TABLE sessoes_estudo_nova (id TEXT PRIMARY KEY, tipo TEXT NOT NULL, iniciada_em TEXT NOT NULL)",
			"INSERT INTO sessoes_estudo_nova SELECT id, tipo, iniciada_em FROM sessoes_estudo",
			"CREATE TABLE revisoes_sessao (id INTEGER PRIMARY KEY, sessao_id TEXT NOT NULL)",
			"INSERT INTO revisoes_sessao SELECT id, sessao_id FROM revisoes WHERE sessao_id IS NOT NULL",
			"DROP TABLE sessoes_estudo",
			"ALTER TABLE sessoes_estudo_nova RENAME TO sessoes_estudo",
			"UPDATE revisoes SET sessao_id = (SELECT r.sessao_id FROM revisoes_sessao r WHERE r.id = revisoes.id) WHERE id IN (SELECT id FROM revisoes_sessao)",
			"DROP TABLE revisoes_sessao",
		} {
			if _, err := tx.Exec(comando); err != nil {
				return err
			}
		}
		return nil
	})
}

// Fechar libera o arquivo do banco.
func (b *Banco) Fechar() error { return b.db.Close() }

// NovosPorDia é o limite de cards novos por dia.
func (b *Banco) NovosPorDia() int { return b.novosPorDia }

// Transacao roda fn numa transação: confirma se fn devolver nil e desfaz se devolver erro.
func (b *Banco) Transacao(fn func(tx *sql.Tx) error) error {
	ctx := context.Background()
	conn, err := b.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// PRAGMA não vale dentro da transação, e o Turso esquece o da conexão quando ela volta ao pool:
	// liga as chaves estrangeiras antes de cada uma.
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
