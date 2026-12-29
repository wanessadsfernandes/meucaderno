import { useState } from 'react'
import { ArrowDown, ArrowUp, Play, RotateCcw, Zap } from 'lucide-react'
import { api } from '../api'
import { corDaArea, plural } from '../util'
import { Ilus, Nivel, Pontos } from './Pecas'
import NovoAssunto from './NovoAssunto'

// Faixas de acerto: as mesmas do backend (estudo.AcertoFraco) e a de "pronto".
const FAIXAS = [
  { nome: 'Ainda não treinados', classe: 'novo', dica: 'sem respostas ainda', filtro: (a) => a.acerto == null },
  { nome: 'Reforçar', classe: 'fraco', dica: 'menos de 60% de acerto', filtro: (a) => a.acerto != null && a.acerto < 60 },
  { nome: 'Quase lá', classe: 'medio', dica: 'de 60% a 80%', filtro: (a) => a.acerto >= 60 && a.acerto < 80 },
  { nome: 'Pronto', classe: 'forte', dica: '80% ou mais', filtro: (a) => a.acerto >= 80 },
]

const rotuloDia = (dia, i) => (i === 0 ? 'hoje' : String(Number(dia.slice(8))))

function textoRodada({ vencidas, novas, reforco }) {
  const partes = []
  if (vencidas) partes.push(plural(vencidas, 'vencida', 'vencidas'))
  if (novas) partes.push(plural(novas, 'nova', 'novas'))
  if (reforco) partes.push(`${reforco} de reforço`)
  return partes.length > 1 ? `${partes.slice(0, -1).join(', ')} e ${partes.at(-1)}` : partes[0]
}

// O que o cartão da rodada diz: o que falta da rodada aberta, a próxima ou por que não há rodada.
function descricaoDaRodada({ rodada_aberta: aberta, rodada, assuntos }, preparando) {
  if (aberta) {
    const n = aberta.faltam.total
    return `${n === 1 ? 'Falta 1' : `Faltam ${n}`} das ${aberta.total} perguntas: ${textoRodada(aberta.faltam)}. Termine esta rodada para montar a próxima.`
  }
  if (rodada.total) return `${rodada.total} perguntas misturando os assuntos: ${textoRodada(rodada)}.`
  if (preparando) return 'A IA está escrevendo as perguntas. A rodada fica pronta em alguns segundos.'
  if (assuntos.some((a) => a.perguntas === 0)) return 'A IA não conseguiu escrever as perguntas. Clique em "tentar de novo" num assunto abaixo.'
  return 'Nada para treinar agora.'
}

/** Visão geral da preparação: prontidão, a próxima rodada, os assuntos por faixa e a agenda até a data. */
export default function PreparacaoGeral({ painel, estado, abrindoRodada, onRodada, onTreinar, onMudou, onErro }) {
  const [incluindo, setIncluindo] = useState(false)
  const maxAgenda = Math.max(1, ...painel.agenda.map((d) => d.cards))
  const preparando = painel.assuntos.some((a) => a.preparando)
  const aberta = painel.rodada_aberta // começada e não terminada: só ela pode continuar

  async function incluir(assunto) {
    setIncluindo(true)
    try {
      await api.incluirAssuntos([assunto])
      onMudou()
    } catch (e) {
      onErro(e.message)
    } finally {
      setIncluindo(false)
    }
  }

  async function encerrar() {
    if (!window.confirm('Encerrar a preparação? Os cards continuam no caderno, na revisão normal.')) return
    try {
      await api.encerrarPreparacao()
      onMudou()
    } catch (e) {
      onErro(e.message)
    }
  }

  return (
    <>
      <section className="bloco">
        <div className="kpis">
          <div className="kpi heroi">
            <strong>{painel.prontidao}%</strong>
            <span>de prontidão</span>
            {painel.delta != null && painel.delta !== 0 && (
              <>
                <br />
                <span className="delta" style={{ color: painel.delta > 0 ? 'var(--n-bom)' : 'var(--vermelho)' }}>
                  {painel.delta > 0 ? <ArrowUp className="ic" aria-hidden="true" /> : <ArrowDown className="ic" aria-hidden="true" />}
                  {plural(Math.abs(painel.delta), 'ponto', 'pontos')} na semana
                </span>
              </>
            )}
          </div>
          <div className="kpi"><strong>{Math.max(0, painel.faltam)} {painel.faltam === 1 ? 'dia' : 'dias'}</strong><span>até a entrevista</span></div>
          <div className="kpi"><strong>{painel.perguntas}</strong><span>perguntas, {painel.vistas} já vistas</span></div>
          <div className="kpi"><strong>{painel.rodadas}</strong><span>{painel.rodadas === 1 ? 'rodada feita' : 'rodadas feitas'}</span></div>
        </div>
        <p className="prep-regra">Prontidão é a média do acerto nas últimas 10 respostas de cada assunto; assunto ainda não treinado conta zero.</p>
      </section>

      <section className="prep-rodada">
        <Ilus nome="estante" className="prep-rodada-ilus" />
        <div className="prep-rodada-txt">
          <strong>Rodada {painel.rodadas + 1}{aberta && <small>· em andamento</small>}</strong>
          <span>{descricaoDaRodada(painel, preparando)}</span>
          {aberta && (
            <div className="prep-rodada-progresso">
              <div className="trilho" aria-hidden="true"><b style={{ width: `${(aberta.feitas / aberta.total) * 100}%` }} /></div>
              {aberta.feitas} de {aberta.total}
            </div>
          )}
        </div>
        <div className="prep-rodada-acoes">
          <button className="btn" onClick={() => onRodada(false)} disabled={abrindoRodada || !(aberta || painel.rodada.total)}>
            {abrindoRodada ? <><Pontos />{aberta ? 'Abrindo…' : 'Montando…'}</>
              : aberta ? <><Play className="ic" aria-hidden="true" />Continuar a rodada</>
                : <><Zap className="ic" aria-hidden="true" />Começar a rodada</>}
          </button>
          {!aberta && painel.fracos > 0 && (
            <button className="btn sec" onClick={() => onRodada(true)} disabled={abrindoRodada}>Só os fracos ({painel.fracos})</button>
          )}
        </div>
      </section>

      <section className="bloco">
        <div className="bloco-cab">
          <div><h2>Assuntos</h2><p className="sub">Do mais fraco ao mais forte. Clique num assunto para treinar só ele.</p></div>
        </div>
        {FAIXAS.map((f) => {
          const lista = painel.assuntos.filter(f.filtro).sort((x, y) => (x.acerto ?? 0) - (y.acerto ?? 0))
          if (!lista.length) return null
          return (
            <div key={f.nome} className={`prep-faixa ${f.classe}`}>
              <p className="prep-faixa-nome">{f.nome}<small>{f.dica}</small></p>
              {lista.map((a) => {
                // Sem perguntas e sem a IA escrevendo: a geração falhou, o clique pede de novo.
                const falhou = !a.preparando && a.perguntas === 0
                return (
                  <button key={a.id} className="prep-assunto" disabled={a.preparando || incluindo}
                    onClick={() => (falhou ? incluir({ topico_id: a.id }) : onTreinar(a.id))}>
                    <span className="ponto" style={{ background: corDaArea(a.slot) }} />
                    <span className="prep-assunto-nome">{a.nome}<small>{a.area} · {plural(a.perguntas, 'pergunta', 'perguntas')}</small></span>
                    {a.preparando ? <span className="preparando-tag"><Pontos />preparando</span>
                      : falhou ? <span className="preparando-tag"><RotateCcw className="ic" aria-hidden="true" />tentar de novo</span>
                        : <span className="medidor"><span className="trilho"><b style={{ width: `${a.acerto ?? 0}%` }} /></span>{a.acerto ?? 0}%</span>}
                    <Nivel n={a.nivel} />
                  </button>
                )
              })}
            </div>
          )
        })}
        <NovoAssunto estado={estado} jaIncluidos={painel.assuntos.map((a) => ({ topico_id: a.id }))} onIncluir={incluir} ocupado={incluindo} />
      </section>

      {painel.agenda.length > 0 && (
        <section className="bloco">
          <div className="bloco-cab">
            <div>
              <h2>Até a entrevista</h2>
              <p className="sub">As revisões foram encurtadas para caberem antes da data. Depois da entrevista, os cards voltam ao ritmo normal.</p>
            </div>
          </div>
          <div className="prep-agenda" role="img" aria-label={`Cards a revisar por dia: ${painel.agenda.map((d, i) => `${rotuloDia(d.dia, i)}, ${d.cards}`).join('; ')}`}>
            {painel.agenda.map((d, i) => (
              <div key={d.dia} className={i === 0 ? 'hoje' : ''} title={plural(d.cards, 'card', 'cards')}>
                <b style={{ height: `${(d.cards / maxAgenda) * 100}%` }} />
                <small>{rotuloDia(d.dia, i)}</small>
              </div>
            ))}
            <div className="alvo"><Ilus nome="chapeu" className="alvo-ilus" /><small>entrevista</small></div>
          </div>
        </section>
      )}

      <p className="prep-encerrar"><button className="link perigo" onClick={encerrar}>Encerrar a preparação</button> Os cards continuam no caderno, na revisão normal.</p>
    </>
  )
}
