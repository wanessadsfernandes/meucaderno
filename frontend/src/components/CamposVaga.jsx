import { useState } from 'react'
import { diaDaqui } from '../util'

/** Vaga, data e descrição: os campos de criar e de editar a preparação. */
export default function CamposVaga({ vaga, onVaga, data, onData, descricao, onDescricao }) {
  const [hoje] = useState(() => diaDaqui(0))
  return (
    <>
      <div className="grade-campos prep-grade">
        <label>Para que vaga
          <input value={vaga} onChange={(e) => onVaga(e.target.value)} maxLength={120} placeholder="Ex.: Engenharia de IA: agentes e LLMs" autoFocus />
        </label>
        <label>Data da entrevista
          <input type="date" value={data} min={hoje} onChange={(e) => onData(e.target.value)} />
        </label>
      </div>
      <section className="campo">
        <div className="campo-cab"><h3>Descrição da vaga <span className="opcional">(opcional, ajuda muito)</span></h3></div>
        <textarea className="material-texto prep-vaga" aria-label="Descrição da vaga" value={descricao} maxLength={20000}
          onChange={(e) => onDescricao(e.target.value)}
          placeholder="Cole aqui o anúncio da vaga: responsabilidades, requisitos, tecnologias. Arquivos com perguntas ou apostilas vão em Materiais." />
      </section>
    </>
  )
}
