import { useEffect, useState } from 'react'
import { ArrowLeft, Search, Trash2 } from 'lucide-react'
import { api } from '../api'
import { corDaArea, hora, nomeDoDia, plural } from '../util'
import { Pontos } from './Pecas'

/** Histórico do chat: conversas agrupadas por dia, com busca. Apagar não apaga os cards gerados. */
export default function Historico({ atualId, onAbrir, onVoltar, onApagada, onErro }) {
  const [busca, setBusca] = useState('')
  const [conversas, setConversas] = useState(null) // null = carregando

  // Espera a pessoa parar de digitar para não buscar a cada letra.
  useEffect(() => {
    let cancelado = false
    const espera = setTimeout(async () => {
      try {
        const { conversas: lista } = await api.conversas(busca)
        if (!cancelado) setConversas(lista)
      } catch (e) {
        if (!cancelado) { setConversas([]); onErro(e.message) }
      }
    }, busca ? 250 : 0)
    return () => { cancelado = true; clearTimeout(espera) }
  }, [busca, onErro])

  async function apagar(c) {
    if (!window.confirm(`Apagar a conversa "${c.titulo}"?\nOs cards que ela gerou continuam na sua revisão.`)) return
    try {
      await api.excluirConversa(c.id)
      setConversas((l) => l.filter((x) => x.id !== c.id))
      onApagada(c.id)
    } catch (e) {
      onErro(e.message)
    }
  }

  // Agrupa por dia; a lista já vem da mais recente para a mais antiga.
  const grupos = []
  for (const c of conversas ?? []) {
    const dia = nomeDoDia(new Date(c.atualizada_em))
    if (grupos.at(-1)?.dia !== dia) grupos.push({ dia, itens: [] })
    grupos.at(-1).itens.push(c)
  }

  return (
    <div className="historico">
      <div className="hist-topo">
        <button className="voltar" onClick={onVoltar}><ArrowLeft className="ic" aria-hidden="true" />Voltar à conversa</button>
        <label className="hist-busca">
          <Search className="ic" aria-hidden="true" />
          <input value={busca} onChange={(e) => setBusca(e.target.value)} placeholder="Buscar nas conversas" aria-label="Buscar nas conversas" />
        </label>
      </div>
      <div className="hist-rolagem">
        {conversas === null && <div className="carregando"><Pontos />Carregando as conversas…</div>}
        {conversas?.length === 0 && (
          <p className="hist-vazio">
            {busca.trim() ? `Nenhuma conversa com "${busca.trim()}".` : 'Nenhuma conversa ainda. As perguntas que você fizer ficam guardadas aqui.'}
          </p>
        )}
        {grupos.map((g) => (
          <section key={g.dia}>
            <h3 className="hist-dia">{g.dia}</h3>
            <ul className="hist-lista">
              {g.itens.map((c) => (
                <li key={c.id} className={c.id === atualId ? 'atual' : undefined}>
                  <button className="hist-item" onClick={() => onAbrir(c.id)}>
                    <span className="hist-titulo">{c.titulo}</span>
                    <span className="hist-hora">{hora(new Date(c.atualizada_em))}</span>
                    <span className="hist-meta">
                      <span className="ponto" style={{ background: c.topico ? corDaArea(c.slot) : 'var(--ouro)' }} />
                      {[
                        c.topico || 'Pergunta livre',
                        plural(c.perguntas, 'pergunta', 'perguntas'),
                        c.cards > 0 && plural(c.cards, 'card', 'cards'),
                        c.id === atualId && 'aberta agora',
                      ].filter(Boolean).join(', ')}
                    </span>
                  </button>
                  <button className="hist-apagar" onClick={() => apagar(c)} aria-label={`Apagar a conversa "${c.titulo}"`} title="Apagar conversa">
                    <Trash2 className="ic" aria-hidden="true" />
                  </button>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </div>
  )
}
