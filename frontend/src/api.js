// Chamadas ao backend (Go), sempre em /api.

/** Sem internet nem tentamos chamar a IA (a revisão funciona sem ela). */
export const semInternet = () => typeof navigator !== 'undefined' && navigator.onLine === false

/** Erro de um pedido. `offline`: a IA ficou sem internet, dá para seguir sem ela.
 *  `status`: código HTTP (403 = o backend não deixa; a mensagem já explica o motivo). */
export class ErroAPI extends Error {
  constructor(mensagem, offline = false, status = 0) {
    super(mensagem)
    this.offline = offline
    this.status = status
  }
}

async function pedir(caminho, { metodo = 'GET', corpo } = {}) {
  // FormData (formulário com arquivo) vai como está: o navegador monta o multipart e o cabeçalho.
  const formulario = corpo instanceof FormData
  let r
  try {
    r = await fetch(`/api${caminho}`, {
      method: metodo,
      headers: corpo && !formulario ? { 'Content-Type': 'application/json' } : undefined,
      body: corpo ? (formulario ? corpo : JSON.stringify(corpo)) : undefined,
    })
  } catch {
    throw new ErroAPI('Não consegui falar com o servidor. Ele está rodando? (iniciar.bat)')
  }
  if (!r.ok) {
    let msg = `O servidor respondeu com erro ${r.status}.`
    let offline = false
    try {
      const dados = await r.json()
      if (typeof dados.detail === 'string') msg = dados.detail
      offline = dados.offline === true
    } catch { /* corpo sem JSON */ }
    throw new ErroAPI(msg, offline, r.status)
  }
  return r.json()
}

export const api = {
  estado: () => pedir('/estado'),
  aprender: (assunto) => pedir('/aprender', { metodo: 'POST', corpo: { assunto } }),
  comecarTopico: (id) => pedir(`/topicos/${id}/comecar`, { metodo: 'POST' }),
  topico: (id) => pedir(`/topicos/${id}`),
  excluirTopico: (id) => pedir(`/topicos/${id}`, { metodo: 'DELETE' }),
  sugerirTrilha: (objetivo) => pedir('/trilhas/sugerir', { metodo: 'POST', corpo: { objetivo } }),
  salvarTrilha: (area, icone, itens) => pedir('/trilhas', { metodo: 'POST', corpo: { area, icone, itens } }),
  sessao: (topicoId) => pedir(topicoId ? `/sessao?topico_id=${topicoId}` : '/sessao'),
  desafios: (quantidade) => pedir('/sessao/desafios', { metodo: 'POST', corpo: quantidade ? { quantidade } : {} }),
  // Revisão escolhida pela lateral: os cards, ou só a prévia { total, minutos } para a bandeja.
  sessaoEscolhida: (topicos, quais) => pedir('/sessao/escolhida', { metodo: 'POST', corpo: { topicos, quais } }),
  previaEscolhida: (topicos, quais) => pedir('/sessao/escolhida/previa', { metodo: 'POST', corpo: { topicos, quais } }),
  // Confere a alternativa escolhida (ou "não sei"): o backend diz se está certa e sugere a nota.
  conferir: (id, { escolha = null, naoSei = false }) =>
    pedir(`/cards/${id}/conferir`, { metodo: 'POST', corpo: { escolha, nao_sei: naoSei } }),
  // A aula do tópico do card, para consultar durante a revisão (403 quando o nível não deixa).
  teoriaDoCard: (id) => pedir(`/cards/${id}/teoria`),
  corrigir: (id, resposta) => pedir(`/cards/${id}/corrigir`, { metodo: 'POST', corpo: { resposta } }),
  avaliar: (id, nota, resposta) => pedir(`/cards/${id}/avaliar`, { metodo: 'POST', corpo: { nota, resposta } }),
  excluirCards: (ids) => pedir('/cards/excluir', { metodo: 'POST', corpo: { ids } }),
  editarCard: (id, pergunta, resposta) => pedir(`/cards/${id}`, { metodo: 'PATCH', corpo: { pergunta, resposta } }),
  cardsDoChat: (pergunta, resposta, cardId, mensagemId) =>
    pedir('/chat/cards', { metodo: 'POST', corpo: { pergunta, resposta, card_id: cardId ?? null, mensagem_id: mensagemId ?? 0 } }),
  conversas: (busca = '') => pedir(`/conversas${busca.trim() ? `?busca=${encodeURIComponent(busca.trim())}` : ''}`),
  conversa: (id) => pedir(`/conversas/${id}`),
  // A conversa de hoje, se houver ({ conversa: null } num dia novo: o chat começa em branco).
  conversaAtual: () => pedir('/conversas/atual'),
  excluirConversa: (id) => pedir(`/conversas/${id}`, { metodo: 'DELETE' }),
  gerarMaterial: (formulario) => pedir('/material/gerar', { metodo: 'POST', corpo: formulario }),
  salvarMaterial: (dados) => pedir('/material/salvar', { metodo: 'POST', corpo: dados }),
  desempenho: (dias, areaId) => pedir(`/desempenho?dias=${dias}${areaId ? `&area_id=${areaId}` : ''}`),
}

// O backend separa erros da IA do texto normal com este caractere.
const ERRO_CHAT = '\x1e'

/** Envia a conversa em streaming: aoAbrir recebe os ids gravados, aoReceber(texto, erro) cada pedaço.
 *  conversaId 0/null começa uma conversa nova. Devolve { texto, erro } no fim. */
export async function conversar({ mensagens, cardId, conversaId }, { aoAbrir, aoReceber }) {
  let r
  try {
    r = await fetch('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mensagens, card_id: cardId ?? null, conversa_id: conversaId ?? 0 }),
    })
  } catch {
    return { texto: '', erro: 'Não consegui falar com o servidor. Ele está rodando?' }
  }
  if (!r.ok || !r.body) {
    let erro = `O servidor respondeu com erro ${r.status}.`
    try { erro = (await r.json()).detail ?? erro } catch { /* corpo sem JSON */ }
    return { texto: '', erro, status: r.status }
  }
  aoAbrir?.({ conversaId: Number(r.headers.get('X-Conversa-Id')), mensagemId: Number(r.headers.get('X-Mensagem-Id')) })

  const leitor = r.body.getReader()
  const decod = new TextDecoder()
  let bruto = ''
  for (;;) {
    const { done, value } = await leitor.read()
    if (done) break
    bruto += decod.decode(value, { stream: true })
    const [texto, erro] = bruto.split(ERRO_CHAT)
    aoReceber(texto, erro ?? null)
  }
  bruto += decod.decode()
  const [texto, erro] = bruto.split(ERRO_CHAT)
  return { texto, erro: erro ?? null }
}
