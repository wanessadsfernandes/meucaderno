import { ArrowDown, Sparkles } from 'lucide-react'
import { NOME_NIVEL, plural } from '../util'
import MaisPerguntas from './MaisPerguntas'
import { Cantos, Ilus, Nivel } from './Pecas'

/** Fim da sessão: o que mudou de nível, o que vem amanhã e o que fazer agora. */
export default function Fim({ resumo, estado, onAprender, onMais, onErro }) {
  const seq = estado?.sequencia ?? 0
  const amanha = estado?.amanha

  const maisN = estado?.resumo?.pode_mais ?? 0

  const vazio = resumo.feitos === 0
  return (
    <article className="ficha carta fim">
      <Cantos />
      <div className="fim-cab">
        <div>
          <p className="sobre">{vazio ? 'Revisão' : 'Sessão concluída'}</p>
          <h2>{vazio ? 'Você está em dia.' : 'Revisão feita!'}</h2>
          <p className="fim-sub">{vazio ? 'Nada para revisar agora.' : `${plural(resumo.feitos, 'card', 'cards')} em ${plural(resumo.minutos, 'minuto', 'minutos')}.`}</p>
        </div>
        {seq > 0 && <span className="sequencia"><Ilus nome="vela-mini" />{plural(seq, 'dia seguido', 'dias seguidos')}</span>}
      </div>

      {resumo.mudancas.length > 0 && (
        <ul className="lista-mud">
          {resumo.mudancas.map((m) => {
            const sobe = m.para > m.de
            return (
              <li key={m.topico_id} className={sobe ? 'sobe' : 'desce'}>
                {sobe ? <Ilus nome="flor-festa" className="festa-flor" />
                  : <span className="desce-ic"><ArrowDown className="ic" aria-hidden="true" /></span>}
                <span className="mud-texto">
                  <strong>{m.topico}</strong>{' '}
                  {sobe
                    ? `subiu para o nível ${m.para}: ${NOME_NIVEL[m.para]}.`
                    : `voltou para o nível ${m.para}. ${m.motivo}`}
                </span>
                <Nivel n={m.para} />
              </li>
            )
          })}
        </ul>
      )}

      {amanha && (
        <p className="amanha"><Ilus nome="lua-quarto" className="mini" />
          Amanhã: {plural(amanha.revisar, 'card para revisar', 'cards para revisar')}
          {amanha.chat > 0 && ` e ${amanha.chat} que ${amanha.chat === 1 ? 'veio' : 'vieram'} das suas perguntas no chat`}.
        </p>
      )}

      <div className="acoes">
        <button className="btn" onClick={onAprender}><Sparkles className="ic" aria-hidden="true" />Aprender algo novo</button>
        {maisN > 0 && <MaisPerguntas quantas={maisN} classe="btn sec" onMais={onMais} onErro={onErro} />}
      </div>
    </article>
  )
}
