import { useEffect, useState } from 'react'
import { Briefcase } from 'lucide-react'
import { api } from '../api'
import { diaPorExtenso } from '../util'

/** Preparações encerradas. As de antes da análise geral aparecem sem ela. */
export default function PreparacoesAnteriores({ onAbrir, onErro }) {
  const [lista, setLista] = useState([])

  useEffect(() => {
    api.preparacoesAnteriores().then((r) => setLista(r.anteriores)).catch((e) => onErro(e.message))
  }, [onErro])

  if (!lista.length) return null
  return (
    <section className="bloco prep-anteriores">
      <div className="bloco-cab"><div><h2>Preparações anteriores</h2></div></div>
      <ul className="prep-materiais">
        {lista.map((p) => (
          <li key={p.id}>
            <Briefcase className="ic" aria-hidden="true" />
            <span className="prep-mat-nome">
              {p.vaga}
              <small>{[p.empresa, `entrevista em ${diaPorExtenso(p.data_entrevista)}`, p.prontidao == null && 'sem análise'].filter(Boolean).join(' · ')}</small>
            </span>
            {p.prontidao != null && (
              <>
                <span className="selo">{p.prontidao}% de prontidão</span>
                <button className="link" onClick={() => onAbrir(p.id)}>Ver a análise</button>
              </>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
