import { useEffect, useRef, useState } from 'react'
import { ArrowDown, ArrowLeft, Briefcase, X } from 'lucide-react'
import { api, semInternet } from '../api'
import { NOME_NIVEL } from '../util'
import { Escopo } from './Escolha'
import { Ilus, Nivel, Pontos } from './Pecas'
import Ficha from './Ficha'

/** Sessão de revisão, como no Anki: quando cada card volta o backend decide (volta_apos).
 *  Na revisão do dia, as perguntas novas da IA chegam em segundo plano e entram no fim.
 *  Na revisão escolhida (escopo), um selo acima do card mostra o que entrou.
 *  tipoSessao fixa o tipo gravado no histórico (a rodada da preparação); rotulo vira um selo acima do card. */
export default function Sessao({ sessaoId, topicoId, cardsIniciais, escopo, tipoSessao, rotulo, buscarDesafios, onCardAtual, onContagem, onSequencia, onDuvida, onTeoria, onErro, onPausar, onTrocar, onFim }) {
  const [fila, setFila] = useState(null)
  const [pos, setPos] = useState(0)
  const [aguardando, setAguardando] = useState(false)
  const [ultimaMudanca, setUltimaMudanca] = useState(null)
  const [semIA, setSemIA] = useState(false) // sem internet: a revisão segue só com os cards que já existem
  const iniciou = useRef(false)
  const inicio = useRef(0)
  const feitos = useRef(0)
  const mudancas = useRef([])
  const terminou = useRef(false)

  useEffect(() => {
    if (iniciou.current) return // StrictMode roda efeitos duas vezes em desenvolvimento
    iniciou.current = true
    inicio.current = Date.now()
    ;(async () => {
      let base
      try {
        base = cardsIniciais ?? (await api.sessao(topicoId)).cards
      } catch (e) {
        onErro(e.message)
        onPausar()
        return
      }
      setFila(base)
      if (!buscarDesafios) return
      if (semInternet()) { setSemIA(true); return } // nem espera a IA falhar
      setAguardando(true)
      try {
        const { cards } = await api.desafios()
        setFila((f) => {
          const ids = new Set(f.map((c) => c.id))
          return [...f, ...cards.filter((c) => !ids.has(c.id))]
        })
      } catch (e) {
        if (e.offline) setSemIA(true)
        else onErro(`Não deu para criar as perguntas novas agora: ${e.message}`)
      } finally {
        setAguardando(false)
      }
    })()
  }, [topicoId, cardsIniciais, buscarDesafios, onErro, onPausar])

  const card = fila && pos < fila.length ? fila[pos] : null
  const tipo = tipoSessao ?? (topicoId ? 'topico' : escopo ? 'escolhida' : buscarDesafios ? 'dia' : 'extras')
  const sessao = sessaoId ? { id: sessaoId, tipo } : null

  useEffect(() => {
    onCardAtual(card)
  }, [card, onCardAtual])
  useEffect(() => () => onCardAtual(null), [onCardAtual])

  // Contador do que falta, contando o card da tela (o App mostra no rodapé).
  useEffect(() => {
    if (!fila || pos >= fila.length) { onContagem(null); return }
    const n = { novo: 0, aprendendo: 0, revisao: 0 }
    for (const c of fila.slice(pos)) n[c.etapa] += 1
    onContagem({ ...n, etapa: fila[pos].etapa })
  }, [fila, pos, onContagem])
  useEffect(() => () => onContagem(null), [onContagem])

  useEffect(() => {
    if (!fila || card || aguardando || terminou.current) return
    terminou.current = true
    onFim({
      feitos: feitos.current,
      minutos: Math.max(1, Math.round((Date.now() - inicio.current) / 60000)),
      mudancas: mudancas.current,
    })
  }, [fila, card, aguardando, onFim])

  function aoAvaliar(resultado) {
    feitos.current += 1
    onSequencia(resultado.sequencia)
    const { mudanca } = resultado
    setUltimaMudanca(mudanca)
    if (mudanca) {
      mudancas.current = [...mudancas.current.filter((m) => m.topico_id !== mudanca.topico_id), mudanca]
    }
    if (mudanca) {
      // os cards do tópico que já estão na fila passam a mostrar o nível novo (e se a teoria segue liberada)
      setFila((f) => f.map((c) => (c.topico_id === mudanca.topico_id
        ? { ...c, topico_nivel: mudanca.para, teoria_liberada: mudanca.teoria_liberada }
        : c)))
    }
    if (resultado.volta_apos > 0) {
      // volta_apos: depois de quantos cards ele volta (o backend decide); fila menor, vai para o fim.
      setFila((f) => {
        const nova = [...f]
        nova.splice(Math.min(pos + 1 + resultado.volta_apos, nova.length), 0, resultado.card)
        return nova
      })
    }
    setPos((p) => p + 1)
  }

  if (!fila) return <div className="carregando"><Pontos />Montando a sua revisão…</div>

  if (!card) {
    return (
      <div className="carregando" aria-live="polite">
        <Pontos />{aguardando ? 'A IA está escrevendo perguntas novas sobre o que você já estudou…' : 'Fechando a sessão…'}
      </div>
    )
  }

  const total = fila.length
  return (
    <section aria-live="polite">
      <div className="sessao-topo">
        <button className="voltar" onClick={onPausar}><ArrowLeft className="ic" aria-hidden="true" />Pausar</button>
        <div className="trilho" aria-hidden="true"><b style={{ width: `${(pos / total) * 100}%` }} /></div>
        <p className="pagina"><strong>{pos + 1}</strong> de {total}{aguardando ? '+' : ''}</p>
      </div>
      {escopo && <Escopo {...escopo} onTrocar={onTrocar} />}
      {rotulo && <p className="prep-escopo"><Briefcase className="ic" aria-hidden="true" />{rotulo}</p>}
      {semIA && <p className="nota-offline">Sem internet: hoje não há perguntas novas da IA. A revisão segue com os seus cards.</p>}
      {ultimaMudanca && ultimaMudanca.para > ultimaMudanca.de && (
        <div className="festa" role="status">
          <Ilus nome="flor-festa" className="festa-flor" />
          <div>
            <p className="festa-titulo">Subiu de nível!</p>
            <p>
              <strong>{ultimaMudanca.topico}</strong> agora está no nível {ultimaMudanca.para}, <em>{NOME_NIVEL[ultimaMudanca.para]}</em>.
              As próximas perguntas ficam mais difíceis.
            </p>
            <Nivel n={ultimaMudanca.para} />
          </div>
          <button className="festa-fechar" onClick={() => setUltimaMudanca(null)} aria-label="Fechar"><X className="ic" /></button>
        </div>
      )}
      {ultimaMudanca && ultimaMudanca.para < ultimaMudanca.de && (
        <div className="mudanca-nivel desce">
          <ArrowDown className="ic" aria-hidden="true" />
          <span>
            <strong>{ultimaMudanca.topico}</strong> voltou para o nível {ultimaMudanca.para}. As próximas perguntas ficam mais simples.
          </span>
        </div>
      )}
      <Ficha key={`${card.id}-${pos}`} card={card} sessao={sessao} onAvaliado={aoAvaliar} onDuvida={onDuvida} onTeoria={onTeoria} onErro={onErro} />
    </section>
  )
}
