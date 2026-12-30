import { useEffect, useRef } from 'react'
import { ArrowLeft, Briefcase, CalendarDays } from 'lucide-react'
import { FAIXAS, corDaArea, diaPorExtenso, plural } from '../util'
import { FortesEMelhorar } from './Pecas'

const diaDoInstante = (instante) => new Date(instante).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long' })

/** A análise guardada de uma preparação encerrada. nova: aberta logo depois de encerrar. */
export default function AnalisePreparacao({ analise: a, nova, onFechar }) {
  const topo = useRef(null)
  useEffect(() => {
    topo.current?.closest('.painel-rolagem')?.scrollTo({ top: 0 })
  }, [])
  const { sintese } = a

  return (
    <>
      <div className="painel-topo" ref={topo}>
        <div>
          <p className="prep-prazo">
            <CalendarDays className="ic" aria-hidden="true" />
            Encerrada em {diaDoInstante(a.encerrada_em)} · entrevista{a.empresa && ` na ${a.empresa}`} em {diaPorExtenso(a.data_entrevista)}
          </p>
          <h1 className="prep-titulo">{a.vaga}</h1>
        </div>
      </div>

      <section className="bloco">
        <div className="kpis">
          <div className="kpi heroi"><strong>{a.prontidao}%</strong><span>de prontidão no fim</span></div>
          <div className="kpi"><strong>{a.rodadas}</strong><span>{a.rodadas === 1 ? 'rodada feita' : 'rodadas feitas'}</span></div>
          <div className="kpi"><strong>{a.simulados.length}</strong><span>{a.simulados.length === 1 ? 'simulado' : 'simulados'}</span></div>
          <div className="kpi"><strong>{a.respostas}</strong><span>{a.respostas === 1 ? 'resposta' : 'respostas'} em {plural(a.dias, 'dia', 'dias')}</span></div>
        </div>
      </section>

      <section className="bloco">
        <div className="bloco-cab"><div><h2>Avaliação geral</h2><p className="sub">Escrita pela IA a partir dos simulados e do acerto nos assuntos.</p></div></div>
        <p className="an-resumo">{sintese.resumo}</p>
        <FortesEMelhorar fortes={sintese.fortes} melhorar={sintese.melhorar} tituloFortes="Pontos fortes" />
        {sintese.seguir.length > 0 && (
          <div className="an-seguir">
            <h3>Para continuar estudando</h3>
            <ul>{sintese.seguir.map((p, i) => <li key={i}><b>{p.assunto}</b>: {p.o_que}</li>)}</ul>
          </div>
        )}
      </section>

      {a.simulados.length > 0 && (
        <section className="bloco">
          <div className="bloco-cab"><div><h2>Simulados</h2><p className="sub">Respostas boas ou fortes em cada simulado, do primeiro ao último.</p></div></div>
          <ul className="an-sims">
            {a.simulados.map((s, i) => (
              <li key={i}>
                <span>{i + 1}º<small> · {diaDoInstante(s.iniciado_em)}</small></span>
                <span className="trilho" aria-hidden="true"><b style={{ width: `${(s.boas / Math.max(1, s.respostas)) * 100}%` }} /></span>
                <span>{s.boas} de {s.respostas} boas</span>
              </li>
            ))}
          </ul>
        </section>
      )}

      <section className="bloco">
        <div className="bloco-cab"><div><h2>Assuntos no fim</h2><p className="sub">Acerto nas últimas 10 respostas de cada assunto, no dia em que a preparação foi encerrada.</p></div></div>
        {FAIXAS.toReversed().map((f) => {
          const lista = a.assuntos.filter(f.filtro).sort((x, y) => (y.acerto ?? 0) - (x.acerto ?? 0))
          if (!lista.length) return null
          return (
            <div key={f.nome} className={`prep-faixa ${f.classe}`}>
              <p className="prep-faixa-nome">{f.nome}<small>{f.dica}</small></p>
              {lista.map((as) => (
                <div key={`${as.area}/${as.nome}`} className="an-assunto">
                  <span className="ponto" style={{ background: corDaArea(as.slot) }} />
                  <span>{as.nome}<small>{as.area} · {plural(as.perguntas, 'pergunta', 'perguntas')}</small></span>
                  <span className="medidor"><span className="trilho"><b style={{ width: `${as.acerto ?? 0}%` }} /></span>{as.acerto ?? 0}%</span>
                </div>
              ))}
            </div>
          )
        })}
      </section>

      <div className="an-acoes">
        <button className="btn" onClick={onFechar}>
          {nova ? <><Briefcase className="ic" aria-hidden="true" />Preparar outra entrevista</> : <><ArrowLeft className="ic" aria-hidden="true" />Voltar</>}
        </button>
      </div>
    </>
  )
}
