import { useState } from 'react'
import { diaDaqui } from '../util'

/** Vaga, empresa, data e descrição: os campos de criar e de editar a preparação.
 *  dados vem no formato da API; onMudar recebe só o campo que mudou. */
export default function CamposVaga({ dados, onMudar }) {
  const [hoje] = useState(() => diaDaqui(0))
  return (
    <>
      <div className="grade-campos prep-grade">
        <label>Para que vaga
          <input value={dados.vaga} onChange={(e) => onMudar({ vaga: e.target.value })} maxLength={120} placeholder="Ex.: Engenharia de IA: agentes e LLMs" autoFocus />
        </label>
        <label><span>Empresa <span className="opcional">(opcional)</span></span>
          <input value={dados.empresa} onChange={(e) => onMudar({ empresa: e.target.value })} maxLength={80} placeholder="Ex.: MJV" />
        </label>
        <label>Data da entrevista
          <input type="date" value={dados.data_entrevista} min={hoje} onChange={(e) => onMudar({ data_entrevista: e.target.value })} />
        </label>
      </div>
      <section className="campo">
        <div className="campo-cab"><h3>Descrição da vaga <span className="opcional">(opcional, ajuda muito)</span></h3></div>
        <textarea className="material-texto prep-vaga" aria-label="Descrição da vaga" value={dados.descricao_vaga} maxLength={20000}
          onChange={(e) => onMudar({ descricao_vaga: e.target.value })}
          placeholder="Cole aqui o anúncio da vaga: responsabilidades, requisitos, tecnologias. Arquivos com perguntas ou apostilas vão em Materiais." />
      </section>
    </>
  )
}
