import { useState } from 'react'
import { Plus } from 'lucide-react'

/** Os dois jeitos de pôr mais um assunto na preparação: um tópico do caderno ou um assunto escrito.
 *  onIncluir recebe o assunto no formato da API ({ nome, area, icone, topico_id, nivel }). */
export default function NovoAssunto({ estado, jaIncluidos, onIncluir, ocupado = false }) {
  const [modo, setModo] = useState(null) // null | 'caderno' | 'novo'
  const [topicoId, setTopicoId] = useState('')
  const [nome, setNome] = useState('')
  const [area, setArea] = useState('')

  const areas = estado?.areas ?? []
  const fora = (estado?.topicos ?? []).filter((t) => t.status !== 'fila' && !jaIncluidos.some((a) => a.topico_id === t.id))

  function incluir(e) {
    e.preventDefault()
    if (modo === 'caderno') {
      const t = fora.find((x) => x.id === Number(topicoId))
      const a = areas.find((x) => x.id === t.area_id)
      onIncluir({ nome: t.nome, descricao: '', area: a?.nome ?? '', icone: a?.icone ?? 'livro', topico_id: t.id, nivel: t.nivel })
    } else {
      const a = areas.find((x) => x.nome === area)
      onIncluir({ nome: nome.trim(), descricao: '', area: area || 'Geral', icone: a?.icone ?? 'livro', topico_id: 0, nivel: 1 })
    }
    setModo(null)
    setTopicoId('')
    setNome('')
  }

  if (!modo) {
    return (
      <div className="prep-incluir">
        {fora.length > 0 && (
          <button type="button" className="btn-mini" onClick={() => setModo('caderno')}><Plus className="ic" aria-hidden="true" />Incluir um tópico que já estudo</button>
        )}
        <button type="button" className="btn-mini" onClick={() => setModo('novo')}><Plus className="ic" aria-hidden="true" />Escrever outro assunto</button>
      </div>
    )
  }

  return (
    <form className="prep-incluir-form" onSubmit={incluir}>
      {modo === 'caderno' ? (
        <label>Tópico do caderno
          <select value={topicoId} onChange={(e) => setTopicoId(e.target.value)} autoFocus>
            <option value="">Escolha…</option>
            {fora.map((t) => <option key={t.id} value={t.id}>{t.nome}</option>)}
          </select>
        </label>
      ) : (
        <>
          <label>Assunto
            <input value={nome} onChange={(e) => setNome(e.target.value)} maxLength={100} placeholder="Ex.: Avaliação de LLMs" autoFocus />
          </label>
          <label>Área
            <select value={area} onChange={(e) => setArea(e.target.value)}>
              <option value="">Geral</option>
              {areas.map((a) => <option key={a.id} value={a.nome}>{a.nome}</option>)}
            </select>
          </label>
        </>
      )}
      <button type="submit" className="btn-mini" disabled={ocupado || (modo === 'caderno' ? !topicoId : nome.trim().length < 2)}>
        <Plus className="ic" aria-hidden="true" />Incluir
      </button>
      <button type="button" className="btn-mini" onClick={() => setModo(null)}>Cancelar</button>
    </form>
  )
}
