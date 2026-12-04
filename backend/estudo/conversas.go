package estudo

import (
	"database/sql"
	"strings"
)

// Histórico do chat. Cada resposta da IA fica ligada aos cards que gerou (mensagem_cards),
// para que reabrir a conversa mostre os cards de novo.

// ConversaResumo é uma linha da lista do histórico.
type ConversaResumo struct {
	ID           int64  `json:"id"`
	Titulo       string `json:"titulo"` // a primeira pergunta
	Topico       string `json:"topico"` // tópico do card aberto na primeira pergunta; "" = pergunta livre
	Slot         *int   `json:"slot"`   // cor da área do tópico; null sem tópico
	CriadaEm     string `json:"criada_em"`
	AtualizadaEm string `json:"atualizada_em"`
	Perguntas    int    `json:"perguntas"`
	Cards        int    `json:"cards"`
}

// MensagemSalva é uma fala da conversa. Cards só existe nas respostas da IA.
type MensagemSalva struct {
	ID    int64  `json:"id"`
	Papel string `json:"papel"` // "eu" ou "ia"
	Texto string `json:"texto"`
	Cards []Card `json:"cards"`
}

// Conversa é a conversa inteira, para reabrir no chat (no JSON, os campos do resumo ficam no
// mesmo nível de "mensagens").
type Conversa struct {
	ConversaResumo
	Mensagens []MensagemSalva `json:"mensagens"`
}

// tamanhoTitulo limita o título (a primeira pergunta), em caracteres.
const tamanhoTitulo = 160

// CriarConversa abre uma conversa nova. topicoID 0 = pergunta livre (NULL no banco).
func CriarConversa(tx *sql.Tx, titulo string, topicoID int64) (int64, error) {
	titulo = strings.Join(strings.Fields(titulo), " ")
	if r := []rune(titulo); len(r) > tamanhoTitulo {
		titulo = string(r[:tamanhoTitulo]) + "…"
	}
	var topico any
	if topicoID != 0 {
		topico = topicoID
	}
	agoraTxt := instante(agora())
	res, err := tx.Exec("INSERT INTO conversas (titulo, topico_id, criada_em, atualizada_em) VALUES (?, ?, ?, ?)",
		titulo, topico, agoraTxt, agoraTxt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// SalvarMensagem grava uma fala e marca a conversa como atualizada agora (ela sobe na lista).
// Devolve ErrNaoEncontrado se a conversa não existe.
func SalvarMensagem(tx *sql.Tx, conversaID int64, papel, texto string) (int64, error) {
	agoraTxt := instante(agora())
	res, err := tx.Exec("UPDATE conversas SET atualizada_em = ? WHERE id = ?", agoraTxt, conversaID)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, ErrNaoEncontrado
	}
	res, err = tx.Exec("INSERT INTO mensagens_chat (conversa_id, papel, texto, criada_em) VALUES (?, ?, ?, ?)",
		conversaID, papel, texto, agoraTxt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AtualizarMensagem troca o texto de uma fala: a resposta da IA é gravada vazia antes do
// streaming (para o id já ir no cabeçalho) e recebe o texto completo no fim.
func AtualizarMensagem(tx *sql.Tx, id int64, texto string) error {
	_, err := tx.Exec("UPDATE mensagens_chat SET texto = ? WHERE id = ?", texto, id)
	return err
}

// ExcluirMensagem apaga uma fala (a resposta da IA que falhou antes de escrever qualquer coisa).
func ExcluirMensagem(tx *sql.Tx, id int64) error {
	_, err := tx.Exec("DELETE FROM mensagens_chat WHERE id = ?", id)
	return err
}

// LigarCards registra os cards que uma resposta da IA gerou. Se a mensagem já foi apagada,
// não faz nada (o WHERE EXISTS evita o erro de chave estrangeira).
func LigarCards(tx *sql.Tx, mensagemID int64, cardIDs []int64) error {
	for _, id := range cardIDs {
		_, err := tx.Exec(`INSERT OR IGNORE INTO mensagem_cards (mensagem_id, card_id)
			SELECT ?, ? WHERE EXISTS (SELECT 1 FROM mensagens_chat WHERE id = ?)`, mensagemID, id, mensagemID)
		if err != nil {
			return err
		}
	}
	return nil
}

// ExcluirConversa apaga a conversa e as falas dela. Os cards que ela gerou continuam.
func ExcluirConversa(tx *sql.Tx, id int64) error {
	res, err := tx.Exec("DELETE FROM conversas WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// selectConversa é a parte comum da lista e de uma conversa só; conta perguntas e cards.
const selectConversa = `
	SELECT c.id, c.titulo, COALESCE(t.nome, ''), a.slot, c.criada_em, c.atualizada_em,
	       (SELECT COUNT(*) FROM mensagens_chat m WHERE m.conversa_id = c.id AND m.papel = 'eu'),
	       (SELECT COUNT(*) FROM mensagem_cards mc JOIN mensagens_chat m ON m.id = mc.mensagem_id
	         WHERE m.conversa_id = c.id)
	FROM conversas c
	LEFT JOIN topicos t ON t.id = c.topico_id
	LEFT JOIN areas a ON a.id = t.area_id`

func consultarConversas(tx *sql.Tx, resto string, args ...any) ([]ConversaResumo, error) {
	linhas, err := tx.Query(selectConversa+" "+resto, args...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []ConversaResumo{}
	for linhas.Next() {
		var c ConversaResumo
		if err := linhas.Scan(&c.ID, &c.Titulo, &c.Topico, &c.Slot, &c.CriadaEm, &c.AtualizadaEm, &c.Perguntas, &c.Cards); err != nil {
			return nil, err
		}
		lista = append(lista, c)
	}
	return lista, linhas.Err()
}

// ListarConversas devolve as conversas, da mais recente para a mais antiga. Com busca, só as
// que têm o texto no título ou em alguma fala (sem diferenciar maiúsculas em letras sem acento).
func ListarConversas(tx *sql.Tx, busca string, limite int) ([]ConversaResumo, error) {
	busca = strings.TrimSpace(busca)
	if busca == "" {
		return consultarConversas(tx, "ORDER BY c.atualizada_em DESC LIMIT ?", limite)
	}
	// Escapa os curingas do LIKE para buscar o texto literal.
	padrao := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(busca) + "%"
	return consultarConversas(tx, `WHERE c.titulo LIKE ? ESCAPE '\'
		OR EXISTS (SELECT 1 FROM mensagens_chat m WHERE m.conversa_id = c.id AND m.texto LIKE ? ESCAPE '\')
		ORDER BY c.atualizada_em DESC LIMIT ?`, padrao, padrao, limite)
}

// ConversaDeHoje devolve a conversa mais recente se ela foi usada hoje; senão, nil (o chat
// começa em branco num dia novo).
func ConversaDeHoje(tx *sql.Tx) (*Conversa, error) {
	ultima, err := consultarConversas(tx, "ORDER BY c.atualizada_em DESC LIMIT 1")
	if err != nil || len(ultima) == 0 {
		return nil, err
	}
	if dia(lerInstante(ultima[0].AtualizadaEm)) != dia(agora()) {
		return nil, nil
	}
	return ObterConversa(tx, ultima[0].ID)
}

// ObterConversa devolve a conversa com todas as falas e os cards de cada resposta.
func ObterConversa(tx *sql.Tx, id int64) (*Conversa, error) {
	resumo, err := consultarConversas(tx, "WHERE c.id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(resumo) == 0 {
		return nil, ErrNaoEncontrado
	}
	conversa := &Conversa{ConversaResumo: resumo[0], Mensagens: []MensagemSalva{}}

	linhas, err := tx.Query("SELECT id, papel, texto FROM mensagens_chat WHERE conversa_id = ? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	posicao := map[int64]int{} // id da mensagem -> índice dela em conversa.Mensagens
	for linhas.Next() {
		m := MensagemSalva{Cards: []Card{}}
		if err := linhas.Scan(&m.ID, &m.Papel, &m.Texto); err != nil {
			return nil, err
		}
		posicao[m.ID] = len(conversa.Mensagens)
		conversa.Mensagens = append(conversa.Mensagens, m)
	}
	if err := linhas.Err(); err != nil {
		return nil, err
	}

	// Primeiro as ligações card -> mensagem, depois todos os cards numa consulta só.
	ligacoes, err := tx.Query(`SELECT mc.mensagem_id, mc.card_id FROM mensagem_cards mc
		JOIN mensagens_chat m ON m.id = mc.mensagem_id WHERE m.conversa_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer ligacoes.Close()
	donoDoCard := map[int64]int64{} // id do card -> id da mensagem
	var ids []int64
	for ligacoes.Next() {
		var mensagemID, cardID int64
		if err := ligacoes.Scan(&mensagemID, &cardID); err != nil {
			return nil, err
		}
		donoDoCard[cardID] = mensagemID
		ids = append(ids, cardID)
	}
	if err := ligacoes.Err(); err != nil {
		return nil, err
	}
	cards, err := CardsPorIDs(tx, ids)
	if err != nil {
		return nil, err
	}
	for _, c := range cards {
		i := posicao[donoDoCard[c.ID]]
		conversa.Mensagens[i].Cards = append(conversa.Mensagens[i].Cards, c)
	}
	return conversa, nil
}
