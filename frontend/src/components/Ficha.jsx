import { useEffect, useRef, useState } from 'react'
import { BookOpen, Check, CircleHelp, Eye, ListChecks, Lock, MessagesSquare, Pencil, Sparkles } from 'lucide-react'
import { api, semInternet } from '../api'
import { aoVerTeoria } from '../teoriaVista'
import { corDaArea } from '../util'
import { Cantos, Ilus, Nivel, Pontos } from './Pecas'

// Cada nota é uma fase da lua: quanto mais fácil, mais cheia.
const NOTAS = [
  { n: 1, classe: 'errei', nome: 'Errei', fase: 'lua-nova' },
  { n: 2, classe: 'dificil', nome: 'Difícil', fase: 'lua-quarto' },
  { n: 3, classe: 'bom', nome: 'Bom', fase: 'lua-gibosa' },
  { n: 4, classe: 'facil', nome: 'Fácil', fase: 'lua-cheia' },
]

const pareceCodigo = (t) => /\n|[;{}()=<>|$]/.test(t)

/** Um card da revisão: virar (flash), escolher (múltipla) ou escrever e receber correção (aberta). */
export default function Ficha({ card, sessao, onAvaliado, onDuvida, onTeoria, onErro }) {
  // fases: pergunta → resposta (flash, múltipla, "não sei") | corrigindo → corrigido (aberta)
  // Sem a IA para corrigir a aberta: corrigindo → comparar, e você mesmo dá a nota.
  const [fase, setFase] = useState('pergunta')
  const [escolhida, setEscolhida] = useState(null)
  const [conferencia, setConferencia] = useState(null) // { certa, correta, nota_sugerida }
  const [conferindo, setConferindo] = useState(false)
  const [texto, setTexto] = useState('')
  const [correcao, setCorrecao] = useState(null)
  const [enviando, setEnviando] = useState(false)
  const [motivoSemIA, setMotivoSemIA] = useState('')
  // Tempo de resposta: da pergunta na tela até virar, escolher ou enviar (a espera pela IA não conta).
  const [mostradaEm] = useState(() => performance.now())
  const respondeuEm = useRef(null)
  const marcarResposta = () => { respondeuEm.current ??= performance.now() }
  // A teoria deste card apareceu antes da resposta: o card volta antes (os botões já mostram).
  const [consultou, setConsultou] = useState(false)
  useEffect(() => aoVerTeoria((id) => {
    if (id === card.id && respondeuEm.current == null) setConsultou(true)
  }), [card.id])
  const intervalos = consultou ? (card.intervalos_teoria ?? card.intervalos) : card.intervalos

  const podeAvaliar = fase === 'resposta' || fase === 'corrigido' || fase === 'comparar'
  // A nota sugerida vem pronta: da IA (aberta) ou do backend (alternativa, "não sei").
  const sugerida = fase === 'corrigido' ? (correcao?.nota_sugerida ?? null) : (conferencia?.nota_sugerida ?? null)

  // O backend confere a alternativa ({ escolha }) ou o "não sei" ({ naoSei: true }).
  async function conferir(pedido) {
    if (conferindo) return
    marcarResposta()
    setConferindo(true)
    try {
      setConferencia(await api.conferir(card.id, pedido))
      setFase('resposta')
    } catch (e) {
      onErro(e.message)
      setEscolhida(null)
    } finally {
      setConferindo(false)
    }
  }

  function escolher(i) {
    if (escolhida !== null || conferindo) return
    setEscolhida(i)
    conferir({ escolha: i })
  }

  async function avaliar(nota) {
    if (enviando) return
    setEnviando(true)
    try {
      const resposta = card.tipo === 'aberta' ? texto : card.tipo === 'multipla' ? card.opcoes[escolhida] : null
      const tempo = Math.round((respondeuEm.current ?? performance.now()) - mostradaEm)
      onAvaliado(await api.avaliar(card.id, { nota, resposta: resposta || null, sessao, tempo_ms: tempo, teoria: consultou }))
    } catch (e) {
      onErro(e.message)
      setEnviando(false)
    }
  }

  function virar() {
    marcarResposta()
    setFase('resposta')
  }

  async function corrigir() {
    marcarResposta()
    if (semInternet()) {
      setMotivoSemIA('Sem internet, a IA não corrigiu.')
      setFase('comparar')
      return
    }
    setFase('corrigindo')
    try {
      setCorrecao(await api.corrigir(card.id, texto))
      setFase('corrigido')
    } catch (e) {
      // Falha da IA não trava a revisão: você compara com a resposta esperada.
      setMotivoSemIA(e.offline ? 'Sem internet, a IA não corrigiu.' : `A IA não conseguiu corrigir agora (${e.message}).`)
      setFase('comparar')
    }
  }

  useEffect(() => {
    function tecla(e) {
      if (e.target.matches?.('input, textarea') || e.ctrlKey || e.metaKey || e.altKey) return
      if (e.key === ' ' && card.tipo === 'flash' && fase === 'pergunta') {
        e.preventDefault()
        virar()
      } else if (podeAvaliar && ['1', '2', '3', '4'].includes(e.key)) {
        avaliar(Number(e.key))
      } else if (card.tipo === 'multipla' && fase === 'pergunta' && ['a', 'b', 'c', 'd'].includes(e.key.toLowerCase())) {
        const i = 'abcd'.indexOf(e.key.toLowerCase())
        if (i < card.opcoes.length) escolher(i)
      }
    }
    window.addEventListener('keydown', tecla)
    return () => window.removeEventListener('keydown', tecla)
  })

  const instrucao = {
    flash: { Icone: Eye, texto: 'Pense na resposta e depois vire o card.' },
    multipla: { Icone: ListChecks, texto: 'Escolha uma alternativa.' },
    aberta: {
      Icone: Pencil,
      texto: fase === 'corrigido' ? 'A IA corrigiu sua resposta.'
        : fase === 'comparar' ? 'Compare sua resposta com a esperada.'
          : 'Escreva com suas palavras. A IA corrige e explica.',
    },
  }[card.tipo]

  return (
    <article className="ficha" style={{ '--cor': corDaArea(card.slot) }}>
      <Cantos />
      <div className="ficha-cab">
        <div className="ficha-assunto">
          <div>
            <small><span className="ponto" style={{ background: corDaArea(card.slot) }} /> {card.area}</small>
            <strong>{card.topico}</strong>
          </div>
        </div>
        <div className="ficha-dir">
          {card.entrevista && <span className="selo novo"><MessagesSquare className="ic" aria-hidden="true" /> Pergunta de entrevista</span>}
          {card.novo && card.origem === 'desafio' && <span className="selo novo"><Sparkles className="ic" aria-hidden="true" /> Pergunta nova</span>}
          {card.novo && card.origem === 'chat' && <span className="selo">Da sua pergunta no chat</span>}
          <Nivel n={card.topico_nivel} />
        </div>
      </div>

      <p className="instrucao"><instrucao.Icone className="ic" aria-hidden="true" />{instrucao.texto}</p>
      <p className="pergunta">{card.pergunta}</p>
      {card.contexto && <p className="contexto resposta-texto">{card.contexto}</p>}

      {card.tipo === 'flash' && (fase === 'pergunta' ? (
        <div className="acoes">
          <button className="btn" onClick={virar} title="Atalho: espaço">
            <Eye className="ic" aria-hidden="true" />Mostrar resposta
          </button>
        </div>
      ) : (
        <>
          <p className="resposta">
            <span className="rotulo"><Check className="ic" aria-hidden="true" />Resposta</span><br />
            <span className="resposta-texto">{card.resposta}</span>
          </p>
          {card.explicacao && <div className="explicacao">{card.explicacao}</div>}
        </>
      ))}

      {card.tipo === 'multipla' && (
        <>
          <ul className="opcoes">
            {card.opcoes.map((o, i) => {
              let cls = ''
              if (conferencia) cls = i === conferencia.correta ? 'certa' : i === escolhida ? 'errada' : ''
              return (
                <li key={i}>
                  <button
                    className={`opcao ${cls}`}
                    disabled={escolhida !== null}
                    onClick={() => escolher(i)}
                    title={`Atalho: tecla ${'ABCD'[i]}`}
                  >
                    <span className="letra">{'ABCD'[i]}</span><span className="txt">{o}</span>
                  </button>
                </li>
              )
            })}
          </ul>
          {conferencia && (
            <div className="explicacao">
              <strong>{conferencia.certa ? 'Isso!' : 'Não é essa.'}</strong> {card.explicacao || card.resposta}
            </div>
          )}
        </>
      )}

      {card.tipo === 'aberta' && (fase === 'pergunta' || fase === 'corrigindo') && (
        <>
          <label className="sr-only" htmlFor={`resposta-${card.id}`}>Sua resposta</label>
          <textarea
            id={`resposta-${card.id}`}
            className="digitar"
            value={texto}
            onChange={(e) => setTexto(e.target.value)}
            spellCheck={false}
            disabled={fase === 'corrigindo'}
            placeholder="Sua resposta"
            onKeyDown={(e) => { if (e.key === 'Enter' && (e.ctrlKey || e.metaKey) && texto.trim()) corrigir() }}
          />
          <div className="acoes">
            <button className="btn" onClick={corrigir} disabled={!texto.trim() || fase === 'corrigindo'} title="Atalho: Ctrl+Enter">
              {fase === 'corrigindo' ? <><Pontos />Corrigindo…</> : <><Check className="ic" aria-hidden="true" />Corrigir</>}
            </button>
            <button className="btn sec" onClick={() => conferir({ naoSei: true })} disabled={fase === 'corrigindo' || conferindo}>Não sei, mostrar a resposta</button>
          </div>
        </>
      )}

      {card.tipo === 'aberta' && fase === 'resposta' && (
        <>
          <div className="resposta-esperada">
            <span><Check className="ic" aria-hidden="true" />Resposta</span>
            <pre className={pareceCodigo(card.resposta) ? '' : 'so-texto'}>{card.resposta}</pre>
          </div>
          {card.explicacao && <div className="explicacao">{card.explicacao}</div>}
        </>
      )}

      {card.tipo === 'aberta' && fase === 'comparar' && (
        <>
          <p className="nota-offline">{motivoSemIA} Veja se a sua resposta diz o mesmo que a esperada e escolha a nota.</p>
          <div className="resposta-esperada sua">
            <span><Pencil className="ic" aria-hidden="true" />Sua resposta</span>
            <pre className={pareceCodigo(texto) ? '' : 'so-texto'}>{texto}</pre>
          </div>
          <div className="resposta-esperada">
            <span><Check className="ic" aria-hidden="true" />Resposta esperada</span>
            <pre className={pareceCodigo(card.resposta) ? '' : 'so-texto'}>{card.resposta}</pre>
          </div>
          {card.explicacao && <div className="explicacao">{card.explicacao}</div>}
        </>
      )}

      {card.tipo === 'aberta' && fase === 'corrigido' && correcao && (
        <Correcao texto={texto} correcao={correcao} card={card} />
      )}

      {podeAvaliar && (
        <div className="avaliar">
          <p>{sugerida && fase === 'corrigido' ? 'A IA sugeriu uma nota (destacada). Você pode trocar.' : 'Como foi?'}</p>
          <div className="notas">
            {NOTAS.map(({ n, classe, nome, fase }) => (
              <button
                key={n}
                className={`nota ${classe}${sugerida === n ? ' sugerida' : ''}`}
                onClick={() => avaliar(n)}
                disabled={enviando}
                title={`Atalho: tecla ${n}`}
              >
                <Ilus nome={fase} className="fase" /><strong>{nome}</strong><small>{intervalos?.[n]}</small>
              </button>
            ))}
          </div>
        </div>
      )}

      <div className="ajudas">
        {card.teoria_liberada ? (
          <button className="duvida" onClick={onTeoria}><BookOpen className="ic" aria-hidden="true" />Rever a teoria</button>
        ) : (
          <span className="duvida trancada" title="Neste nível, a resposta tem que sair da memória">
            <Lock className="ic" aria-hidden="true" />Teoria fechada neste nível
          </span>
        )}
        <button className="duvida" onClick={onDuvida}><CircleHelp className="ic" aria-hidden="true" />Não entendi, perguntar sobre este card</button>
      </div>
    </article>
  )
}

function Correcao({ texto, correcao, card }) {
  const erros = correcao.pontos.filter((p) => p.tipo === 'erro')
  const acertos = correcao.pontos.filter((p) => p.tipo === 'acerto')
  const codigo = pareceCodigo(texto) || pareceCodigo(card.resposta)
  return (
    <>
      <div className="corrigida">
        <pre className={codigo ? '' : 'so-texto'}>{texto}</pre>
        <div className="margem">
          {erros.map((p, i) => (
            <p key={`e${i}`}><span className="n">{i + 1}</span><span>{p.texto}</span></p>
          ))}
          {acertos.map((p, i) => (
            <p key={`a${i}`} className="ok"><span>✓</span><span>{p.texto}</span></p>
          ))}
        </div>
      </div>
      <div className="veredito"><span className="nota-ia">{correcao.veredito}</span> {correcao.resumo}</div>
      {correcao.resposta_corrigida && correcao.resposta_corrigida.trim() !== texto.trim() && (
        <div className="resposta-esperada">
          <span><Check className="ic" aria-hidden="true" />Como fica corrigida</span>
          <pre className={codigo ? '' : 'so-texto'}>{correcao.resposta_corrigida}</pre>
        </div>
      )}
    </>
  )
}
