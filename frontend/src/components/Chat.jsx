import { useCallback, useEffect, useImperativeHandle, useRef, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { Check, CircleAlert, History, Plus, Send, X } from 'lucide-react'
import { api, conversar } from '../api'
import { corDaArea, hora, nomeDoDia } from '../util'
import { Ilus, Pontos } from './Pecas'
import Historico from './Historico'
import Teoria from './Teoria'

let proximoId = 1

/** Painel da direita: perguntas livres ou sobre o card atual. O backend grava a conversa e
 *  transforma cada pergunta em cards. */
export default function Chat({ ref, cardAtual, onCardsCriados, onErro }) {
  const [mensagens, setMensagens] = useState([])
  const [entrada, setEntrada] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [semContextoDe, setSemContextoDe] = useState(null)
  const [conversaId, setConversaId] = useState(null) // null = conversa nova, ainda não salva
  const [reaberta, setReaberta] = useState(null) // quando a conversa reaberta do histórico começou
  const [vista, setVista] = useState('conversa') // 'conversa', 'historico' ou 'teoria'
  const campo = useRef(null)
  const lista = useRef(null)
  const jaPerguntou = useRef(false) // para não trocar a conversa se a pessoa já começou a digitar
  const rolarProFim = useRef(false)

  const contexto = cardAtual && cardAtual.id !== semContextoDe ? cardAtual : null

  // Usado pelo App: "Não entendi"/"Explicar de outro jeito" (perguntar) e "Rever a teoria".
  useImperativeHandle(ref, () => ({
    abrirTeoria() {
      if (!enviando && cardAtual?.teoria_liberada) setVista('teoria')
    },
    perguntar(texto, enviarJa) {
      setVista('conversa')
      if (enviarJa) enviar(texto)
      else {
        setEntrada(texto)
        requestAnimationFrame(() => campo.current?.focus())
      }
    },
  }))

  // Mostra uma conversa gravada. As respostas voltam com os cards que geraram.
  const mostrarConversa = useCallback((c) => {
    setMensagens(c.mensagens.map((m) => ({
      id: proximoId++,
      papel: m.papel,
      texto: m.texto,
      mensagemId: m.id,
      cards: m.cards,
      cardsEstado: m.cards.length ? 'ok' : undefined,
      salva: true,
    })))
    setConversaId(c.id)
    setReaberta(new Date(c.criada_em))
    setVista('conversa')
    rolarProFim.current = true
  }, [])

  const abrirConversa = useCallback(async (id) => {
    try {
      mostrarConversa(await api.conversa(id))
    } catch (e) {
      onErro?.(e.message)
    }
  }, [mostrarConversa, onErro])

  // Ao abrir o app, continua a conversa de hoje (o backend decide qual; num dia novo, nenhuma).
  useEffect(() => {
    let cancelado = false
    api.conversaAtual()
      .then(({ conversa }) => {
        if (!cancelado && !jaPerguntou.current && conversa) mostrarConversa(conversa)
      })
      .catch(() => {}) // sem histórico, o chat só começa vazio
    return () => { cancelado = true }
  }, [mostrarConversa])

  function novaConversa() {
    setMensagens([])
    setConversaId(null)
    setReaberta(null)
    setVista('conversa')
    requestAnimationFrame(() => campo.current?.focus())
  }

  // A conversa aberta foi apagada no histórico: o chat fica em branco (sem sair do histórico).
  function aoApagar(id) {
    if (id !== conversaId) return
    setMensagens([])
    setConversaId(null)
    setReaberta(null)
  }

  // Durante a resposta, rola só até a pergunta encostar no topo (lê-se do começo);
  // se a pessoa rolar por conta própria, o chat para de mexer.
  const perguntaNoTopo = useRef(null) // id da última pergunta enviada
  const seguindo = useRef(false)
  const ultimaRolagem = useRef(0) // onde o próprio chat deixou a rolagem

  useEffect(() => {
    const el = lista.current
    if (el && rolarProFim.current) { // conversa reaberta: mostra o fim, onde ela parou
      rolarProFim.current = false
      el.scrollTop = el.scrollHeight
      return
    }
    const pergunta = el?.querySelector(`[data-id="${perguntaNoTopo.current}"]`)
    if (!seguindo.current || !pergunta) return
    const topo = pergunta.getBoundingClientRect().top - el.getBoundingClientRect().top + el.scrollTop - 12
    el.scrollTop = Math.min(topo, el.scrollHeight - el.clientHeight)
    ultimaRolagem.current = el.scrollTop
  }, [mensagens])

  function aoRolar() {
    // a rolagem saiu de onde o chat a deixou: foi a pessoa, então ela assume o controle
    if (seguindo.current && Math.abs(lista.current.scrollTop - ultimaRolagem.current) > 4) seguindo.current = false
  }

  const atualizar = (id, mudancas) =>
    setMensagens((ms) => ms.map((m) => (m.id === id ? { ...m, ...(typeof mudancas === 'function' ? mudancas(m) : mudancas) } : m)))

  async function enviar(textoBruto) {
    const texto = textoBruto.trim()
    if (!texto || enviando) return
    jaPerguntou.current = true
    setVista('conversa') // perguntou lendo a teoria: mostra a resposta
    setEnviando(true)
    setEntrada('')
    const historico = [
      ...mensagens.filter((m) => !m.erro && m.texto).map((m) => ({ papel: m.papel, texto: m.texto })),
      { papel: 'eu', texto },
    ]
    const idIa = proximoId + 1
    proximoId += 2
    const cardId = contexto?.id ?? null
    perguntaNoTopo.current = idIa - 1
    seguindo.current = true
    setMensagens((ms) => [
      ...ms,
      { id: idIa - 1, papel: 'eu', texto },
      { id: idIa, papel: 'ia', texto: '', carregando: true },
    ])

    let mensagemId = 0 // id da resposta no histórico, para ligar a ela os cards que vão ser criados
    const { texto: resposta, erro } = await conversar(
      { mensagens: historico, cardId, conversaId },
      {
        aoAbrir: (ids) => { setConversaId(ids.conversaId); mensagemId = ids.mensagemId },
        aoReceber: (t, e) => atualizar(idIa, { texto: t, erro: e }),
      },
    )
    atualizar(idIa, { texto: resposta, erro, carregando: false })
    setEnviando(false)
    if (erro || !resposta.trim()) return

    atualizar(idIa, { cardsEstado: 'criando' })
    try {
      const { cards } = await api.cardsDoChat(texto, resposta, cardId, mensagemId)
      atualizar(idIa, { cards, cardsEstado: 'ok' })
      onCardsCriados?.()
    } catch {
      atualizar(idIa, { cardsEstado: 'falhou' })
    }
  }

  async function removerCards(id, ids, restantes) {
    try {
      if (ids.length) await api.excluirCards(ids)
      atualizar(id, (m) => ({
        cards: m.cards.filter((c) => !ids.includes(c.id)),
        cardsEstado: restantes ? 'ok' : 'removidos',
      }))
      onCardsCriados?.()
    } catch {
      atualizar(id, { cardsEstado: 'ok' })
    }
  }

  return (
    <aside className="painel chat" aria-label="Perguntar à IA" data-vista={vista}>
      <Ilus nome="ramo" className="ramo" />
      <div className="chat-cab">
        <h2><Ilus nome="bola" className="bola" />Perguntar à IA</h2>
        <div className="chat-linha">
          {contexto ? (
            <span className="ctx">
              <span className="ponto" style={{ background: corDaArea(contexto.slot) }} />
              Sobre o card atual: {contexto.topico}
              <button onClick={() => setSemContextoDe(contexto.id)} aria-label="Perguntar sem o contexto do card">
                <X className="ic" aria-hidden="true" />
              </button>
            </span>
          ) : (
            <span className="ctx vazio">Pergunta livre</span>
          )}
          <div className="chat-acoes">
            <button
              className="chat-acao"
              aria-pressed={vista === 'historico'}
              onClick={() => setVista((v) => (v === 'historico' ? 'conversa' : 'historico'))}
              disabled={enviando}
              title={enviando ? 'Espere a resposta terminar' : 'Ver as conversas anteriores'}
            >
              <History className="ic" aria-hidden="true" />Histórico
            </button>
            <button className="chat-acao" onClick={novaConversa} disabled={enviando || (!mensagens.length && vista === 'conversa')} title="Começar uma conversa nova">
              <Plus className="ic" aria-hidden="true" />Nova
            </button>
          </div>
        </div>
      </div>

      {vista === 'teoria' && (
        <Teoria
          card={cardAtual}
          onVoltar={() => setVista('conversa')}
          onPedirIA={() => enviar('Explique a teoria por trás deste card, como uma aula curta.')}
        />
      )}

      {vista === 'historico' && (
        <Historico
          atualId={conversaId}
          onAbrir={abrirConversa}
          onVoltar={() => setVista('conversa')}
          onApagada={aoApagar}
          onErro={onErro}
        />
      )}

      {/* hidden (e não "não renderizar") guarda a rolagem da conversa enquanto o histórico está aberto */}
      <div className="mensagens" ref={lista} onScroll={aoRolar} aria-live="polite" hidden={vista !== 'conversa'}>
        {reaberta && mensagens.length > 0 && (
          <p className="conversa-data">Conversa de {nomeDoDia(reaberta).toLowerCase()}, {hora(reaberta)}</p>
        )}
        {mensagens.length === 0 && (
          <div className="chat-vazio">
            <strong>Pergunte qualquer coisa</strong>
            Se estiver revisando, a IA já sabe qual é o card. Cada pergunta vira cards na sua revisão de amanhã.
          </div>
        )}
        {mensagens.map((m) => (m.papel === 'eu' ? (
          <div key={m.id} data-id={m.id} className="msg eu">{m.texto}</div>
        ) : (
          <MensagemIa key={m.id} m={m} onRemover={removerCards} />
        )))}
      </div>

      <div className="atalhos-chat" hidden={vista !== 'conversa'}>
        {contexto && !enviando && ['Explique de outro jeito', 'Dê um exemplo'].map((t) => (
          <button key={t} onClick={() => enviar(t)}>{t}</button>
        ))}
      </div>
      <form className="chat-form" hidden={vista === 'historico'} onSubmit={(e) => { e.preventDefault(); enviar(entrada) }}>
        <div className="compor">
          <textarea
            ref={campo}
            rows={1}
            value={entrada}
            onChange={(e) => setEntrada(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); enviar(entrada) }
            }}
            placeholder="Pergunte qualquer coisa"
            aria-label="Sua pergunta"
          />
          <button className="enviar" type="submit" aria-label="Enviar" disabled={enviando || !entrada.trim()}>
            <Send className="ic" aria-hidden="true" />
          </button>
        </div>
        <p className="chat-dica">Enter envia; Shift+Enter pula uma linha.</p>
      </form>
    </aside>
  )
}

function MensagemIa({ m, onRemover }) {
  if (m.erro && !m.texto) {
    return <div className="msg erro" role="alert"><CircleAlert className="ic" aria-hidden="true" />{m.erro}</div>
  }
  return (
    <>
      <div className="msg ia md">
        {m.texto ? <ReactMarkdown remarkPlugins={[remarkGfm]}>{m.texto}</ReactMarkdown> : <span className="digitando"><Pontos />Pensando…</span>}
        <AvisoCards m={m} onRemover={onRemover} />
      </div>
      {m.erro && <div className="msg erro" role="alert"><CircleAlert className="ic" aria-hidden="true" />{m.erro}</div>}
    </>
  )
}

function AvisoCards({ m, onRemover }) {
  const [editando, setEditando] = useState(false)
  const [manter, setManter] = useState(null)

  if (!m.cardsEstado) return null
  if (m.cardsEstado === 'criando') return <p className="auto-cards"><span className="digitando"><Pontos />Criando cards para a sua revisão…</span></p>
  if (m.cardsEstado === 'falhou') return <p className="auto-cards falhou">Não deu para criar os cards desta pergunta.</p>
  if (m.cardsEstado === 'removidos') return <p className="auto-cards removidos">Cards removidos. Esta conversa não vai entrar na revisão.</p>

  const cards = m.cards ?? []
  if (editando) {
    const marcados = manter ?? new Set(cards.map((c) => c.id))
    return (
      <div className="auto-cards">
        <strong>Quais ficam na revisão?</strong>
        {cards.map((c) => (
          <label key={c.id}>
            <input
              type="checkbox"
              checked={marcados.has(c.id)}
              onChange={() => {
                const n = new Set(marcados)
                if (n.has(c.id)) n.delete(c.id)
                else n.add(c.id)
                setManter(n)
              }}
            />
            {c.pergunta}
          </label>
        ))}
        <div className="msg-acoes" style={{ marginTop: 6 }}>
          <button onClick={() => {
            const remover = cards.filter((c) => !marcados.has(c.id)).map((c) => c.id)
            setEditando(false)
            setManter(null)
            onRemover(m.id, remover, cards.length - remover.length)
          }}>Salvar</button>
          <button onClick={() => { setEditando(false); setManter(null) }}>Cancelar</button>
        </div>
      </div>
    )
  }

  return (
    <details className="auto-cards">
      <summary>
        <Check className="ic" aria-hidden="true" />
        {cards.length} {cards.length === 1 ? 'card' : 'cards'} na sua revisão <span className="mais">ver</span>
      </summary>
      <ul>
        {cards.map((c, i) => (
          <li key={c.id}>{c.pergunta}{i === 0 && <span style={{ color: 'var(--apagado)' }}> (sua pergunta)</span>}</li>
        ))}
      </ul>
      <p style={{ margin: '0 0 8px', color: 'var(--apagado)' }}>
        {m.salva ? `Estão na sua revisão, em ${cards[0]?.topico}.` : `Entram na revisão de amanhã, em ${cards[0]?.topico}.`}
      </p>
      <div className="msg-acoes">
        <button onClick={() => setEditando(true)}>Editar</button>
        <button onClick={() => onRemover(m.id, cards.map((c) => c.id), 0)}>Desfazer</button>
      </div>
    </details>
  )
}
