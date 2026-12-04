import { useEffect, useState } from 'react'
import { ArrowDown, ArrowUp, Equal } from 'lucide-react'
import { api } from '../api'
import { corDaArea, plural, textoSobreArea } from '../util'
import { Nivel, Pontos } from './Pecas'

const RAMPA = ['#EDE3D2', '#D9C9F2', '#B49CE8', '#7E5FB8', '#33204F'] // pergaminho → ameixa
const TINTA = '#33204F'
const fmtDia = (iso) => new Date(`${iso}T12:00:00`).toLocaleDateString('pt-BR', { day: 'numeric', month: 'short' })

/** Aba Desempenho: acerto, constância, previsão e nível por tópico. */
export default function Desempenho({ areas, onReforcar }) {
  const [dias, setDias] = useState(30)
  const [areaId, setAreaId] = useState(null)
  const [dados, setDados] = useState(null)
  const [erro, setErro] = useState(null)
  const [dica, setDica] = useState(null)

  useEffect(() => {
    let vivo = true
    api.desempenho(dias, areaId)
      .then((d) => { if (vivo) { setDados(d); setErro(null) } })
      .catch((e) => { if (vivo) setErro(e.message) })
    return () => { vivo = false }
  }, [dias, areaId])

  // tooltip compartilhado pelos gráficos
  const ligar = (valor, rotulo) => {
    const mostrar = (ev) => {
      const r = ev.currentTarget.getBoundingClientRect()
      const x = ev.clientX || r.left + r.width / 2
      const y = ev.clientY || r.top
      setDica({ x: Math.min(x + 12, window.innerWidth - 200), y: y - 54, valor, rotulo })
    }
    return { onPointerMove: mostrar, onFocus: mostrar, onPointerLeave: () => setDica(null), onBlur: () => setDica(null) }
  }

  return (
    <div className="centro-inner" role="tabpanel">
      <div className="painel-topo">
        <h1>Seu desempenho</h1>
        <div className="filtros">
          <div className="seg" role="group" aria-label="Período">
            {[7, 30, 90].map((d) => (
              <button key={d} aria-pressed={dias === d} onClick={() => setDias(d)}>{d} dias</button>
            ))}
          </div>
          {areas.length > 1 && (
            <div className="seg" role="group" aria-label="Área">
              <button aria-pressed={areaId === null} onClick={() => setAreaId(null)}>Todas</button>
              {areas.map((a) => (
                <button key={a.id} aria-pressed={areaId === a.id} onClick={() => setAreaId(a.id)}>
                  <span className="ponto" style={{ background: corDaArea(a.slot) }} />{a.nome}
                </button>
              ))}
            </div>
          )}
        </div>
      </div>

      {erro && <div className="aviso" role="alert"><p>{erro}</p></div>}
      {!dados ? (
        !erro && <div className="carregando"><Pontos />Carregando…</div>
      ) : (
        <>
          <section className="bloco">
            <div className="kpis">
              <div className="kpi heroi">
                <strong>{dados.acerto ?? '–'}{dados.acerto != null && '%'}</strong>
                <span>{dados.acerto != null ? `de acerto em ${dados.dias} dias` : `sem revisões nos últimos ${dados.dias} dias`}</span>
                {dados.delta != null && dados.delta !== 0 && (
                  <>
                    <br />
                    <span className="delta" style={{ color: dados.delta > 0 ? 'var(--n-bom)' : 'var(--vermelho)' }}>
                      {dados.delta > 0 ? <ArrowUp className="ic" aria-hidden="true" /> : <ArrowDown className="ic" aria-hidden="true" />}
                      {plural(Math.abs(dados.delta), 'ponto', 'pontos')} {dados.delta > 0 ? 'a mais' : 'a menos'} que antes
                    </span>
                  </>
                )}
              </div>
              <div className="kpi"><strong>{dados.cards}</strong><span>cards revisados</span></div>
              <div className="kpi"><strong>{dados.dias_com_estudo} de {dados.dias}</strong><span>dias com estudo</span></div>
              <div className="kpi"><strong>{plural(dados.sequencia, 'dia', 'dias')}</strong><span>seguidos</span></div>
            </div>
          </section>

          <Bloco
            titulo="Onde você estudou"
            sub={`Cards revisados por área nos últimos ${dados.dias} dias`}
            tabela={['Área', 'Cards', dados.por_area.map((a) => [a.area, a.cards])]}
          >
            <BarraAreas porArea={dados.por_area} ligar={ligar} />
          </Bloco>

          <Bloco
            titulo="Constância"
            sub="Cards revisados por dia, últimas 15 semanas"
            tabela={['Dia', 'Cards', dados.calendario.slice(-14).map((d) => [fmtDia(d.dia), d.cards])]}
          >
            <Calendario dias={dados.calendario} ligar={ligar} />
          </Bloco>

          <div className="grade-2">
            <Bloco
              titulo="Acerto por semana"
              sub="Cards marcados como Bom ou Fácil"
              tabela={['Semana de', 'Acerto', dados.semanas.map((s) => [s.rotulo, s.acerto == null ? 'sem revisões' : `${s.acerto}%`])]}
            >
              <LinhaAcerto semanas={dados.semanas} ligar={ligar} />
            </Bloco>
            <Bloco
              titulo="Próximos 7 dias"
              sub="Cards que vão vencer, sem os novos"
              tabela={['Dia', 'Cards', dados.previsao.map((p) => [p.rotulo, p.cards])]}
            >
              <ColunasPrevisao previsao={dados.previsao} ligar={ligar} />
            </Bloco>
          </div>

          <section className="bloco">
            <div className="bloco-cab">
              <div>
                <h2>Nível por tópico</h2>
                <p className="sub">{dados.regra_nivel}</p>
              </div>
            </div>
            {dados.topicos.length === 0 ? (
              <p className="vazio-grafico">Nenhum tópico em estudo ainda.</p>
            ) : (
              <table className="topicos-lista">
                <thead><tr><th>Tópico</th><th>Nível</th><th className="col-opc">Acerto</th><th>Últimos 7 dias</th></tr></thead>
                <tbody>
                  {dados.topicos.map((t) => (
                    <tr key={t.id}>
                      <td>
                        <div className="nome-t">
                          <span className="ponto" style={{ background: corDaArea(t.slot) }} />
                          <div><strong>{t.nome}</strong><br /><span style={{ color: 'var(--apagado)', fontSize: 13 }}>{t.area}</span></div>
                        </div>
                      </td>
                      <td><Nivel n={t.nivel} /></td>
                      <td className="col-opc">
                        {t.acerto == null ? <span style={{ color: 'var(--apagado)' }}>–</span> : (
                          <div className="medidor"><div className="trilho"><b style={{ width: `${t.acerto}%` }} /></div>{t.acerto}%</div>
                        )}
                      </td>
                      <td>
                        <span className={`tend ${t.tendencia}`}>
                          {t.tendencia === 'sobe' ? <ArrowUp className="ic" aria-hidden="true" /> : t.tendencia === 'desce' ? <ArrowDown className="ic" aria-hidden="true" /> : <Equal className="ic" aria-hidden="true" />}
                          <span>{t.texto}</span>
                        </span>
                        {t.reforcar && (
                          <><br /><button className="link" style={{ marginTop: 4 }} onClick={() => onReforcar(t.id)}>Reforçar agora</button></>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </section>
        </>
      )}
      {dica && (
        <div className="dica" role="tooltip" style={{ left: dica.x, top: dica.y }}>
          <b>{dica.valor}</b>{dica.rotulo}
        </div>
      )}
    </div>
  )
}

function Bloco({ titulo, sub, tabela, children }) {
  const [comoTabela, setComoTabela] = useState(false)
  const [c1, c2, linhas] = tabela
  return (
    <section className="bloco">
      <div className="bloco-cab">
        <div><h2>{titulo}</h2><p className="sub">{sub}</p></div>
        <button className="ver-tabela" onClick={() => setComoTabela((v) => !v)}>
          {comoTabela ? 'Ver como gráfico' : 'Ver como tabela'}
        </button>
      </div>
      {comoTabela ? (
        <table className="tabela-vista">
          <thead><tr><th>{c1}</th><th>{c2}</th></tr></thead>
          <tbody>{linhas.map(([a, b], i) => <tr key={i}><td>{a}</td><td>{b}</td></tr>)}</tbody>
        </table>
      ) : children}
    </section>
  )
}

function BarraAreas({ porArea, ligar }) {
  const total = porArea.reduce((s, a) => s + a.cards, 0)
  if (!total) return <p className="vazio-grafico">Nenhuma revisão neste período.</p>
  return (
    <>
      <div className="segmentada" role="img" aria-label={porArea.map((a) => `${a.area}: ${a.cards} cards`).join(', ')}>
        {porArea.map((a) => {
          const pct = Math.round((a.cards / total) * 100)
          return (
            <div
              key={a.area}
              tabIndex={0}
              style={{ flex: a.cards, background: corDaArea(a.slot), color: textoSobreArea(a.slot) }}
              {...ligar(`${a.cards} cards`, ` em ${a.area} (${pct}%)`)}
            >
              {pct >= 12 ? `${pct}%` : ''}
            </div>
          )
        })}
      </div>
      <div className="legenda">
        {porArea.map((a) => <span key={a.area}><i style={{ background: corDaArea(a.slot) }} />{a.area}</span>)}
      </div>
    </>
  )
}

function Calendario({ dias, ligar }) {
  const cel = 22, gap = 4, esq = 32, topo = 18
  const nSem = Math.ceil(dias.length / 7)
  const W = esq + nSem * (cel + gap), H = topo + 7 * (cel + gap)
  const nivel = (n) => (n === 0 ? 0 : n < 8 ? 1 : n < 16 ? 2 : n < 26 ? 3 : 4)
  return (
    <>
      <div style={{ overflowX: 'auto' }}>
        <svg className="graf" viewBox={`0 0 ${W} ${H}`} width={W} height={H} style={{ width: W, maxWidth: 'none' }} role="img" aria-label="Calendário de cards revisados por dia">
          {['seg', 'qua', 'sex'].map((t, i) => <text key={t} x={0} y={topo + i * 2 * (cel + gap) + 15}>{t}</text>)}
          {dias.map((d, i) => {
            const col = Math.floor(i / 7), lin = i % 7
            const data = new Date(`${d.dia}T12:00:00`)
            return (
              <g key={d.dia}>
                {lin === 0 && data.getDate() <= 7 && (
                  <text x={esq + col * (cel + gap)} y={11}>{data.toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '')}</text>
                )}
                <rect
                  className="cel"
                  x={esq + col * (cel + gap)} y={topo + lin * (cel + gap)} width={cel} height={cel} rx={3}
                  fill={RAMPA[nivel(d.cards)]}
                  tabIndex={0}
                  aria-label={`${fmtDia(d.dia)}: ${d.cards} cards`}
                  {...ligar(d.cards, ` ${d.cards === 1 ? 'card' : 'cards'} em ${fmtDia(d.dia)}`)}
                />
              </g>
            )
          })}
        </svg>
      </div>
      <div className="escala" aria-hidden="true">menos {RAMPA.map((c) => <i key={c} style={{ background: c }} />)} mais</div>
    </>
  )
}

function LinhaAcerto({ semanas, ligar }) {
  const [foco, setFoco] = useState(null)
  if (!semanas.some((s) => s.acerto != null)) return <p className="vazio-grafico">Ainda sem revisões nas últimas 8 semanas.</p>
  const W = 380, H = 190, esq = 34, dir = 34, topo = 12, base = 24
  const valores = semanas.map((s) => s.acerto).filter((v) => v != null)
  const min = Math.min(50, Math.floor(Math.min(...valores) / 25) * 25), max = 100
  const ult = semanas.length - 1
  const x = (i) => esq + (i * (W - esq - dir)) / ult
  const y = (v) => topo + ((max - v) / (max - min)) * (H - topo - base)

  // trechos contínuos (semanas sem revisão quebram a linha)
  const trechos = []
  let atual = []
  semanas.forEach((s, i) => {
    if (s.acerto == null) { if (atual.length) trechos.push(atual); atual = [] } else atual.push(i)
  })
  if (atual.length) trechos.push(atual)
  const ultimoComValor = semanas.findLastIndex((s) => s.acerto != null)
  const marcas = [min, (min + max) / 2, max]

  function mover(ev) {
    const bb = ev.currentTarget.ownerSVGElement.getBoundingClientRect()
    const i = Math.max(0, Math.min(ult, Math.round((((ev.clientX - bb.left) * W) / bb.width - esq) / ((W - esq - dir) / ult))))
    setFoco(i)
    const s = semanas[i]
    ligar(s.acerto == null ? '–' : `${s.acerto}%`, s.acerto == null ? ` sem revisões na semana de ${s.rotulo}` : ` de acerto, semana de ${s.rotulo}`).onPointerMove(ev)
  }

  return (
    <svg className="graf" viewBox={`0 0 ${W} ${H}`} role="img" aria-label="Linha da porcentagem de acerto por semana">
      {marcas.map((v) => (
        <g key={v}>
          <line x1={esq} x2={W - dir} y1={y(v)} y2={y(v)} stroke="#E3D5BD" strokeWidth={1} />
          <text x={esq - 6} y={y(v) + 4} textAnchor="end">{v}%</text>
        </g>
      ))}
      {[0, 3, ult].map((i) => <text key={i} x={x(i)} y={H - 6} textAnchor="middle">{semanas[i].rotulo}</text>)}
      {trechos.map((t) => {
        const pts = t.map((i) => `${x(i)},${y(semanas[i].acerto)}`).join(' ')
        return (
          <g key={t[0]}>
            {t.length > 1 && <polygon points={`${x(t[0])},${y(min)} ${pts} ${x(t[t.length - 1])},${y(min)}`} fill={TINTA} opacity={0.1} />}
            {t.length > 1
              ? <polyline points={pts} fill="none" stroke={TINTA} strokeWidth={2} strokeLinejoin="round" strokeLinecap="round" />
              : <circle cx={x(t[0])} cy={y(semanas[t[0]].acerto)} r={4} fill={TINTA} />}
          </g>
        )
      })}
      <circle cx={x(ultimoComValor)} cy={y(semanas[ultimoComValor].acerto)} r={4.5} fill={TINTA} stroke="#fff" strokeWidth={2} />
      <text x={x(ultimoComValor) + 8} y={y(semanas[ultimoComValor].acerto) + 4} style={{ fill: '#2A1B3F', fontWeight: 700, fontSize: 12 }}>
        {semanas[ultimoComValor].acerto}%
      </text>
      {foco != null && (
        <>
          <line x1={x(foco)} x2={x(foco)} y1={topo} y2={H - base} stroke="#2A1B3F" strokeWidth={1} opacity={0.35} />
          {semanas[foco].acerto != null && <circle cx={x(foco)} cy={y(semanas[foco].acerto)} r={4.5} fill={TINTA} stroke="#fff" strokeWidth={2} />}
        </>
      )}
      <rect
        x={esq - 10} y={topo} width={W - esq - dir + 20} height={H - topo - base} fill="transparent"
        onPointerMove={mover}
        onPointerLeave={(ev) => { setFoco(null); ligar('', '').onPointerLeave(ev) }}
      />
    </svg>
  )
}

function ColunasPrevisao({ previsao, ligar }) {
  const W = 380, H = 190, esq = 8, topo = 18, base = 24, larg = 22
  const max = Math.max(5, ...previsao.map((p) => p.cards))
  const faixa = (W - esq * 2) / previsao.length
  const y = (v) => topo + ((max - v) / max) * (H - topo - base)
  return (
    <svg className="graf" viewBox={`0 0 ${W} ${H}`} role="img" aria-label="Colunas com os cards que vencem em cada um dos próximos 7 dias">
      <line x1={esq} x2={W - esq} y1={y(0)} y2={y(0)} stroke="#E3D5BD" strokeWidth={1} />
      {previsao.map((p, i) => {
        const cx = esq + faixa * i + faixa / 2, x0 = cx - larg / 2, y0 = y(p.cards), rr = Math.min(4, y(0) - y0)
        const d = `M${x0},${y(0)} V${y0 + rr} Q${x0},${y0} ${x0 + rr},${y0} H${x0 + larg - rr} Q${x0 + larg},${y0} ${x0 + larg},${y0 + rr} V${y(0)} Z`
        const handlers = ligar(p.cards, ` ${p.cards === 1 ? 'card' : 'cards'} ${i === 0 ? 'para hoje' : `em ${p.rotulo}`}`)
        return (
          <g key={p.rotulo + i}>
            {p.cards > 0 && <path d={d} className="col" fill={i === 0 ? TINTA : '#B49CE8'} />}
            <rect
              x={cx - faixa / 2 + 2} y={topo} width={faixa - 4} height={H - topo - base} fill="transparent"
              tabIndex={0} aria-label={`${p.rotulo}: ${p.cards} cards`} {...handlers}
            />
            <text x={cx} y={y0 - 5} textAnchor="middle" style={{ fill: '#2A1B3F', fontWeight: 700 }}>{p.cards}</text>
            <text x={cx} y={H - 6} textAnchor="middle">{p.rotulo}</text>
          </g>
        )
      })}
    </svg>
  )
}
