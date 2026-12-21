import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, Lock, Sparkles } from 'lucide-react'
import { api } from '../api'
import { teoriaApareceu } from '../teoriaVista'
import { corDaArea } from '../util'
import Markdown from './Markdown'
import { IconeArea, Pontos } from './Pecas'

/** Aula do tópico do card da tela, no painel da direita (acompanha o card).
 *  Se pode ser vista, o backend decide: o 403 traz o motivo, mostrado com o cadeado. */
export default function Teoria({ card, onVoltar, onPedirIA }) {
  const cardId = card?.id ?? null
  // resultado do último pedido: { cardId, topico } | { cardId, trancada: motivo } | { cardId, falhou: motivo }
  const [res, setRes] = useState(null)

  useEffect(() => {
    if (cardId == null) return
    let cancelado = false
    api.teoriaDoCard(cardId)
      .then((topico) => { if (!cancelado) setRes({ cardId, topico }) })
      .catch((e) => {
        if (cancelado) return
        setRes(e.status === 403 ? { cardId, trancada: e.message } : { cardId, falhou: e.message })
      })
    return () => { cancelado = true }
  }, [cardId])

  // Card novo do mesmo tópico (e liberado): a aula fica na tela enquanto carrega, sem piscar.
  const mesmoTopico = card?.teoria_liberada && res?.topico && res.topico.id === card.topico_id
  const atual = res?.cardId === cardId ? res : mesmoTopico ? res : null
  const carregando = cardId != null && !atual
  const topico = atual?.topico

  // Avisa quando a aula está de fato na tela (no celular o painel pode estar escondido).
  const aula = useRef(null)
  const [naTela, setNaTela] = useState(false)
  const temAula = !!topico?.aula
  useEffect(() => {
    if (!temAula || !aula.current) return
    const observador = new IntersectionObserver(([e]) => setNaTela(e.isIntersecting))
    observador.observe(aula.current)
    return () => { observador.disconnect(); setNaTela(false) }
  }, [topico?.id, temAula])
  useEffect(() => {
    if (naTela && cardId != null) teoriaApareceu(cardId)
  }, [naTela, cardId])

  return (
    <div className="teoria">
      <div className="teoria-topo">
        <button className="voltar" onClick={onVoltar}><ArrowLeft className="ic" aria-hidden="true" />Voltar ao chat</button>
        {topico && (
          <div className="teoria-titulo" style={{ '--cor': corDaArea(topico.slot) }}>
            <span className="icone-area"><IconeArea nome={topico.icone} /></span>
            <div><small>Teoria do card, em {topico.area}</small><strong>{topico.nome}</strong></div>
          </div>
        )}
      </div>
      {/* key: ao trocar de tópico, a rolagem volta para o começo da aula */}
      <div className="teoria-rolagem" key={topico?.id ?? 'nenhum'}>
        {cardId == null && <p className="teoria-vazia">Durante a revisão, aqui aparece a teoria do card que está na tela.</p>}
        {carregando && <div className="carregando"><Pontos />Abrindo a teoria…</div>}
        {atual?.trancada && (
          <div className="teoria-vazia">
            <Lock className="ic teoria-cadeado" aria-hidden="true" />
            <p>{atual.trancada}</p>
          </div>
        )}
        {atual?.falhou && <p className="teoria-vazia">Não deu para abrir a teoria agora: {atual.falhou}</p>}
        {topico?.aula && (
          <div className="md" ref={aula}><Markdown>{topico.aula}</Markdown></div>
        )}
        {topico && !topico.aula && (
          <div className="teoria-vazia">
            <p>Este tópico veio do chat ou de um material, por isso não tem aula guardada.</p>
            <button className="btn sec" onClick={onPedirIA}><Sparkles className="ic" aria-hidden="true" />Pedir à IA a teoria deste card</button>
          </div>
        )}
      </div>
    </div>
  )
}
