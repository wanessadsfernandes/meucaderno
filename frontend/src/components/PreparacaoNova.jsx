import { useState } from 'react'
import { Briefcase, Plus, RotateCcw, Sparkles } from 'lucide-react'
import { api } from '../api'
import { corDaArea } from '../util'
import { Cantos, Ilus, Pontos } from './Pecas'
import NovoAssunto from './NovoAssunto'

// Dia local (AAAA-MM-DD) daqui a n dias.
function diaDaqui(n) {
  const d = new Date()
  d.setDate(d.getDate() + n)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** Criar a preparação: a vaga, a data e a descrição; a IA sugere os assuntos e você escolhe. */
export default function PreparacaoNova({ estado, onCriada, onErro }) {
  const [vaga, setVaga] = useState('')
  const [data, setData] = useState(() => diaDaqui(14))
  const [hoje] = useState(() => diaDaqui(0))
  const [descricao, setDescricao] = useState('')
  const [assuntos, setAssuntos] = useState(null) // sugeridos e incluídos, cada um com "marcado"
  const [ocupado, setOcupado] = useState(null) // null | 'sugerindo' | 'criando'

  async function sugerir(e) {
    e.preventDefault()
    setOcupado('sugerindo')
    try {
      const { assuntos: sugeridos } = await api.sugerirAssuntos(vaga.trim(), descricao.trim())
      setAssuntos(sugeridos.map((a) => ({ ...a, marcado: true })))
    } catch (err) {
      onErro(err.message)
    } finally {
      setOcupado(null)
    }
  }

  function incluir(assunto) {
    setAssuntos((lista) => {
      const repetido = lista.some((a) => (assunto.topico_id ? a.topico_id === assunto.topico_id : a.nome.toLowerCase() === assunto.nome.toLowerCase()))
      return repetido ? lista : [...lista, { ...assunto, marcado: true }]
    })
  }

  async function criar() {
    setOcupado('criando')
    try {
      await api.criarPreparacao({
        vaga: vaga.trim(), data_entrevista: data, descricao_vaga: descricao.trim(),
        assuntos: assuntos.filter((a) => a.marcado),
      })
      onCriada()
    } catch (err) {
      onErro(err.message)
      setOcupado(null)
    }
  }

  const marcados = assuntos?.filter((a) => a.marcado).length ?? 0
  const areas = [...new Set((assuntos ?? []).map((a) => a.area))]
  const slot = (nome) => estado?.areas.find((a) => a.nome.toLowerCase() === nome.toLowerCase())?.slot

  return (
    <>
      <h1 className="titulo-pag"><Ilus nome="chapeu" className="titulo-ilus" />Preparar para uma entrevista</h1>
      <p className="sub-pag">Diga para que vaga é e quando. A IA escolhe os assuntos, cria perguntas de entrevista e acelera as revisões até a data.</p>

      <form className="ficha material form prep-form" style={{ '--cor': 'var(--ouro)' }} onSubmit={sugerir}>
        <Cantos quantos={2} />
        <div className="grade-campos prep-grade">
          <label>Para que vaga
            <input value={vaga} onChange={(e) => setVaga(e.target.value)} maxLength={120} placeholder="Ex.: Engenharia de IA: agentes e LLMs" autoFocus />
          </label>
          <label>Data da entrevista
            <input type="date" value={data} min={hoje} onChange={(e) => setData(e.target.value)} />
          </label>
        </div>
        <section className="campo">
          <div className="campo-cab"><h3>Descrição da vaga <span className="opcional">(opcional, ajuda muito)</span></h3></div>
          <textarea className="material-texto prep-vaga" aria-label="Descrição da vaga" value={descricao} maxLength={20000}
            onChange={(e) => setDescricao(e.target.value)}
            placeholder="Cole aqui o anúncio da vaga: responsabilidades, requisitos, tecnologias. Arquivos com perguntas ou apostilas você anexa depois, em Materiais." />
        </section>
        <div className="acoes" style={{ marginTop: 14 }}>
          <button className={`btn${assuntos ? ' sec' : ''}`} type="submit" disabled={!!ocupado || vaga.trim().length < 2}>
            {ocupado === 'sugerindo' ? <><Pontos />A IA está pensando nos assuntos…</>
              : assuntos ? <><RotateCcw className="ic" aria-hidden="true" />Sugerir outros assuntos</>
                : <><Sparkles className="ic" aria-hidden="true" />Sugerir os assuntos</>}
          </button>
        </div>
      </form>

      {assuntos && (
        <>
          <article className="mapa-trilha prep-sugestao">
            <div>
              <p className="mapa-area"><Sparkles className="ic" aria-hidden="true" />O que costuma cair numa vaga assim</p>
              {areas.map((area) => (
                <div key={area} className="prep-grupo">
                  <p className="prep-grupo-nome" style={{ '--cor': corDaArea(slot(area)) }}><span className="ponto" />{area}</p>
                  <ul className="trilha-lista">
                    {assuntos.map((a, i) => a.area === area && (
                      <li key={`${a.nome}-${i}`}>
                        <label>
                          <input type="checkbox" checked={a.marcado}
                            onChange={() => setAssuntos((l) => l.map((x, j) => (j === i ? { ...x, marcado: !x.marcado } : x)))} />
                          <span>
                            <strong>{a.nome}</strong>
                            <small>{a.topico_id ? `Já está no seu caderno (nível ${a.nivel}): ganha perguntas de entrevista e entra na preparação` : a.descricao}</small>
                          </span>
                        </label>
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
              <NovoAssunto estado={estado} jaIncluidos={assuntos} onIncluir={incluir} />
            </div>
          </article>

          <div className="acoes">
            <button className="btn grande" onClick={criar} disabled={!marcados || !!ocupado || !data}>
              {ocupado === 'criando' ? <><Pontos />Criando…</> : <><Briefcase className="ic" aria-hidden="true" />{marcados ? `Criar a preparação com ${marcados} ${marcados === 1 ? 'assunto' : 'assuntos'}` : 'Marque os assuntos'}</>}
            </button>
          </div>
          <p className="campo-dica">
            <Plus className="ic" aria-hidden="true" />A IA cria 10 perguntas de entrevista por assunto. Elas aparecem nas rodadas da aba Entrevista, fora do limite diário de cards novos.
          </p>
        </>
      )}
    </>
  )
}
