// Package estudo tem as regras do app e o acesso ao banco: tópicos, cards, sessão do dia,
// avaliação com FSRS, nível por tópico e os números do painel de desempenho.
// Não conhece HTTP nem IA.
package estudo

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite" // driver "sqlite" em Go puro (sem cgo)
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
	// Os _pragma valem para cada conexão do pool. _txlock=immediate pega a trava de escrita no
	// início da transação, evitando "database is locked" com escritas simultâneas.
	dsn := caminho + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(esquema); err != nil {
		db.Close()
		return nil, err
	}
	return &Banco{db: db, novosPorDia: novosPorDia}, nil
}

// Fechar libera o arquivo do banco.
func (b *Banco) Fechar() error { return b.db.Close() }

// NovosPorDia é o limite de cards novos por dia.
func (b *Banco) NovosPorDia() int { return b.novosPorDia }

// Transacao roda fn numa transação: confirma se fn devolver nil e desfaz se devolver erro.
func (b *Banco) Transacao(fn func(tx *sql.Tx) error) error {
	tx, err := b.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
