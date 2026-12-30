// Chamadas ao backend (Go), sempre em /api.

/** Sem internet nem tentamos chamar a IA (a revisão funciona sem ela). */
export const semInternet = () => typeof navigator !== 'undefined' && navigator.onLine === false

/** Erro de um pedido. `offline`: a IA ficou sem internet, dá para seguir sem ela.
 *  `status`: código HTTP (403 = o backend não deixa; a mensagem já explica o motivo).
 *  `corpo`: o JSON do erro (as telas de login leem `campo`, `tentativas` e `espera`). */
export class ErroAPI extends Error {
  constructor(mensagem, offline = false, status = 0, corpo = {}) {
    super(mensagem)
    this.offline = offline
    this.status = status
    this.corpo = corpo
  }
}

// Sessão que acabou no meio do uso (401 com "login"): o App mostra o login por cima da tela e os
// pedidos esperam; depois de entrar, eles são repetidos e tudo continua de onde estava.
const ouvintesDaSessao = new Set()
let reentrada = null
let logins = 0 // sobe a cada login de novo: o 401 de um pedido enviado antes dele só repete o pedido

/** Avisa quando a sessão acabar. Devolve a função que para de avisar. */
export function aoTerminarSessao(fn) {
  ouvintesDaSessao.add(fn)
  return () => ouvintesDaSessao.delete(fn)
}

/** Depois de entrar de novo (`entrou`), repete os pedidos que esperavam; senão, eles falham. */
export function retomarSessao(entrou) {
  const r = reentrada
  reentrada = null
  if (!entrou) {
    r?.desistir(new ErroAPI('Sua sessão terminou. Entre de novo para continuar.', false, 401))
    return
  }
  logins++
  r?.continuar()
}

function esperarLogin(desde) {
  if (desde !== logins) return Promise.resolve()
  if (!reentrada) {
    let continuar, desistir
    const promessa = new Promise((sim, nao) => { continuar = sim; desistir = nao })
    reentrada = { promessa, continuar, desistir }
    ouvintesDaSessao.forEach((fn) => fn())
  }
  return reentrada.promessa
}

const lerErro = (r) => r.json().then((d) => d ?? {}, () => ({}))
const pedeLogin = (r, dados) => r.status === 401 && dados.login === true

async function pedir(caminho, { metodo = 'GET', corpo } = {}) {
  // FormData (formulário com arquivo) vai como está: o navegador monta o multipart e o cabeçalho.
  const formulario = corpo instanceof FormData
  const desde = logins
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
    const dados = await lerErro(r)
    if (pedeLogin(r, dados)) {
      await esperarLogin(desde)
      return pedir(caminho, { metodo, corpo })
    }
    const msg = typeof dados.detail === 'string' ? dados.detail : `O servidor respondeu com erro ${r.status}.`
    throw new ErroAPI(msg, dados.offline === true, r.status, dados)
  }
  return r.json()
}

/** Login de conta única: as telas de entrar e o menu da conta. */
export const acesso = {
  estado: () => pedir('/acesso'),
  criar: (codigo, senha, repetir, lembrar) => pedir('/acesso/criar', { metodo: 'POST', corpo: { codigo, senha, repetir, lembrar } }),
  entrar: (senha, lembrar) => pedir('/acesso/entrar', { metodo: 'POST', corpo: { senha, lembrar } }),
  sair: () => pedir('/acesso/sair', { metodo: 'POST' }),
  trocarSenha: (atual, nova, repetir) => pedir('/acesso/senha', { metodo: 'POST', corpo: { atual, nova, repetir } }),
  aparelhos: () => pedir('/acesso/aparelhos'),
  desconectar: (id) => pedir(`/acesso/aparelhos/${id}`, { metodo: 'DELETE' }),
  sairDeTodos: () => pedir('/acesso/sair-de-todos', { metodo: 'POST' }),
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
  // corpo: { nota, resposta, sessao: { id, tipo }, tempo_ms (até responder), teoria (consultada antes) }
  avaliar: (id, corpo) => pedir(`/cards/${id}/avaliar`, { metodo: 'POST', corpo }),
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
  // Preparação para entrevista: { preparacao: null } quando não há uma ativa.
  preparacao: () => pedir('/preparacao'),
  sugerirAssuntos: (vaga, descricao) => pedir('/preparacao/sugerir', { metodo: 'POST', corpo: { vaga, descricao } }),
  criarPreparacao: (dados) => pedir('/preparacao', { metodo: 'POST', corpo: dados }),
  editarPreparacao: (dados) => pedir('/preparacao', { metodo: 'PATCH', corpo: dados }),
  incluirAssuntos: (assuntos) => pedir('/preparacao/assuntos', { metodo: 'POST', corpo: { assuntos } }),
  encerrarPreparacao: () => pedir('/preparacao/encerrar', { metodo: 'POST' }), // devolve a análise
  preparacoesAnteriores: () => pedir('/preparacoes'),
  analisePreparacao: (id) => pedir(`/preparacoes/${id}/analise`),
  rodada: (soFracos) => pedir('/preparacao/rodada', { metodo: 'POST', corpo: { so_fracos: soFracos } }),
  anexarMaterial: (formulario) => pedir('/preparacao/materiais', { metodo: 'POST', corpo: formulario }),
  comecarSimulado: (total) => pedir('/preparacao/simulados', { metodo: 'POST', corpo: { total } }),
  simulado: (id) => pedir(`/preparacao/simulados/${id}`),
  responderSimulado: (id, { texto = '', naoSei = false, falada = false }) =>
    pedir(`/preparacao/simulados/${id}/responder`, { metodo: 'POST', corpo: { texto, nao_sei: naoSei, falada } }),
  encerrarSimulado: (id) => pedir(`/preparacao/simulados/${id}/encerrar`, { metodo: 'POST' }),
  descartarSimulado: (id) => pedir(`/preparacao/simulados/${id}`, { metodo: 'DELETE' }),
}

// O backend separa erros da IA do texto normal com este caractere.
const ERRO_CHAT = '\x1e'

/** Envia a conversa em streaming: aoAbrir recebe os ids gravados, aoReceber(texto, erro) cada pedaço.
 *  conversaId 0/null começa uma conversa nova. Devolve { texto, erro } no fim. */
export async function conversar({ mensagens, cardId, conversaId }, { aoAbrir, aoReceber }) {
  const desde = logins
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
    const dados = await lerErro(r)
    if (pedeLogin(r, dados)) {
      try {
        await esperarLogin(desde)
      } catch (e) {
        return { texto: '', erro: e.message, status: 401 }
      }
      return conversar({ mensagens, cardId, conversaId }, { aoAbrir, aoReceber })
    }
    return { texto: '', erro: dados.detail ?? `O servidor respondeu com erro ${r.status}.`, status: r.status }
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
