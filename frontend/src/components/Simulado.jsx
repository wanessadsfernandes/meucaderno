import { useEffect, useState } from 'react'
import { Keyboard, MessagesSquare, Mic, Play, Send, Sparkles, Square, Trash2, Volume2, VolumeX, Zap } from 'lucide-react'
import { api } from '../api'
import { nomeDoDia, plural } from '../util'
import { calar, falar, temDitado, temLeitura, useDitado } from '../voz'
import { Ilus, Pontos, Seg } from './Pecas'

const LER_EM_VOZ = 'simulado-ler-em-voz'

const ultimaFala = (sim) => sim.falas[sim.falas.length - 1]

/** Simulado de entrevista: a IA é a entrevistadora (lê as perguntas em voz alta, se você quiser),
 *  você responde falando ou digitando, e no fim vem o feedback de cada resposta. */
export default function Simulado({ aberto, feitos, empresa, rodadaAberta, onMudou, onRodada, onErro }) {
  const [sim, setSim] = useState(aberto)
  const [total, setTotal] = useState(8)
  const [lerEmVoz, setLerEmVoz] = useState(() => temLeitura && localStorage.getItem(LER_EM_VOZ) !== 'nao')
  const [ocupado, setOcupado] = useState(null) // null | 'comecando' | 'abrindo' | 'encerrando'

  useEffect(() => calar, [])

  function alternarVoz() {
    const nova = !lerEmVoz
    setLerEmVoz(nova)
    localStorage.setItem(LER_EM_VOZ, nova ? 'sim' : 'nao')
    if (!nova) calar()
  }

  // Mostra o simulado novo e lê a última fala da entrevistadora.
  function mostrar(novo) {
    setSim(novo)
    const fala = ultimaFala(novo)
    if (lerEmVoz && !novo.encerrado && fala?.papel === 'entrevistadora') falar(fala.texto)
  }

  async function executar(tipo, acao) {
    setOcupado(tipo)
    try {
      await acao()
    } catch (e) {
      onErro(e.message)
    } finally {
      setOcupado(null)
    }
  }

  const comecar = () => executar('comecando', async () => {
    mostrar(await api.comecarSimulado(total))
    onMudou()
  })
  const abrir = (id) => executar('abrindo', async () => setSim(await api.simulado(id)))
  const encerrar = () => executar('encerrando', async () => {
    calar()
    setSim(await api.encerrarSimulado(sim.id))
    onMudou()
  })
  async function descartar() {
    if (!window.confirm('Descartar este simulado? As respostas dele não serão avaliadas.')) return
    await executar('encerrando', async () => {
      calar()
      await api.descartarSimulado(sim.id)
      setSim(null)
      onMudou()
    })
  }

  if (sim?.encerrado) {
    return <Feedback sim={sim} rodadaAberta={rodadaAberta} onVoltar={() => setSim(null)} onRodada={onRodada} />
  }
  if (sim) {
    return (
      <Conversa
        sim={sim}
        lerEmVoz={lerEmVoz}
        onAlternarVoz={alternarVoz}
        onResposta={(novo) => { mostrar(novo); onMudou() }}
        onEncerrar={encerrar}
        onDescartar={descartar}
        encerrando={ocupado === 'encerrando'}
        onErro={onErro}
      />
    )
  }

  return (
    <>
      <section className="bloco sim-inicio">
        <Ilus nome="bola" className="sim-inicio-ilus" />
        <div>
          <h2>Simulado de entrevista</h2>
          <p className="sub">
            Uma entrevista como a de verdade{empresa && ` na ${empresa}`}: a entrevistadora começa pedindo que você se apresente
            e alterna perguntas técnicas e comportamentais, no nível da vaga, uma por vez.
            Responda falando ou digitando; a avaliação vem no fim, com o que melhorar.
          </p>
          <div className="sim-opcoes">
            <span className="mat-rotulo">Perguntas</span>
            <Seg rotulo="Quantas perguntas" opcoes={[[5, '5'], [8, '8'], [12, '12']]} valor={total} onMudar={setTotal} />
            {temLeitura && (
              <label className="sim-voz">
                <input type="checkbox" checked={lerEmVoz} onChange={alternarVoz} />Ler as perguntas em voz alta
              </label>
            )}
          </div>
          {!temDitado && <p className="campo-dica">Este navegador não reconhece fala: as respostas serão digitadas. No Chrome ou no Edge dá para responder falando.</p>}
          <div className="acoes">
            <button className="btn" onClick={comecar} disabled={!!ocupado}>
              {ocupado === 'comecando' ? <><Pontos />Chamando a entrevistadora…</> : <><MessagesSquare className="ic" aria-hidden="true" />Começar o simulado</>}
            </button>
          </div>
        </div>
      </section>

      {feitos.length > 0 && (
        <section className="bloco">
          <div className="bloco-cab"><div><h2>Simulados feitos</h2></div></div>
          <ul className="prep-materiais">
            {feitos.map((s) => (
              <li key={s.id}>
                <MessagesSquare className="ic" aria-hidden="true" />
                <span className="prep-mat-nome">{nomeDoDia(new Date(s.iniciado_em))}<small>{plural(s.respostas, 'pergunta', 'perguntas')}</small></span>
                <span className="selo">{s.boas} de {s.respostas} boas</span>
                <button className="link" onClick={() => abrir(s.id)} disabled={!!ocupado}>Ver o feedback</button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  )
}

function Conversa({ sim, lerEmVoz, onAlternarVoz, onResposta, onEncerrar, onDescartar, encerrando, onErro }) {
  const [verTudo, setVerTudo] = useState(false)
  const atual = ultimaFala(sim).pergunta
  const anteriores = sim.falas.filter((f) => f.pergunta < atual).length
  const falas = verTudo ? sim.falas : sim.falas.filter((f) => f.pergunta === atual)

  return (
    <>
      <div className="sessao-topo prep-sim-topo">
        <div className="trilho" aria-hidden="true"><b style={{ width: `${((atual - (sim.terminou ? 0 : 1)) / sim.total) * 100}%` }} /></div>
        <p className="pagina">pergunta <strong>{atual}</strong> de {sim.total}</p>
        {temLeitura && (
          <button className="btn-mini escuro" onClick={onAlternarVoz} aria-pressed={lerEmVoz} title="Ler as perguntas em voz alta">
            {lerEmVoz ? <Volume2 className="ic" aria-hidden="true" /> : <VolumeX className="ic" aria-hidden="true" />}Voz
          </button>
        )}
        <button className="btn-mini escuro" onClick={onEncerrar} disabled={encerrando}>Encerrar e ver o feedback</button>
      </div>

      <div className="entrevista" aria-live="polite">
        {anteriores > 0 && (
          <p className="entrevista-antes">
            {atual - 1 === 1 ? 'Pergunta 1 respondida' : `Perguntas 1 a ${atual - 1} respondidas`} ·{' '}
            <button className="link" onClick={() => setVerTudo((v) => !v)}>{verTudo ? 'esconder' : 'ver'}</button>
          </p>
        )}
        {falas.map((f, i) => (f.papel === 'entrevistadora' ? (
          <div key={i} className="fala entrevistador">
            <Ilus nome="bola" className="fala-ilus" />
            <div>
              <small>Entrevistadora</small>
              {f.texto}
              {temLeitura && (
                <button className="fala-ouvir" onClick={() => falar(f.texto)} aria-label="Ouvir de novo"><Volume2 className="ic" aria-hidden="true" /></button>
              )}
            </div>
          </div>
        ) : (
          <div key={i} className="fala eu">
            <div><small>Você{f.falada ? ' (falado)' : ''}</small>{f.nao_sei ? <em>Não soube responder.</em> : f.texto}</div>
          </div>
        )))}
      </div>

      {encerrando ? (
        <div className="carregando"><Pontos />A IA está avaliando as suas respostas…</div>
      ) : sim.terminou ? (
        <div className="acoes">
          <button className="btn grande" onClick={onEncerrar}><Sparkles className="ic" aria-hidden="true" />Ver o feedback</button>
        </div>
      ) : (
        <Responder key={sim.falas.length} sim={sim} onResposta={onResposta} onDescartar={onDescartar} onErro={onErro} />
      )}
    </>
  )
}

const minutosESegundos = (s) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`

/** A caixa de resposta: falar (o texto aparece enquanto você fala e dá para corrigir) ou digitar. */
function Responder({ sim, onResposta, onDescartar, onErro }) {
  const [modo, setModo] = useState(temDitado ? 'voz' : 'texto')
  const [editado, setEditado] = useState(null) // o texto depois de mexer nele; null = o que o ditado ouviu
  const [enviando, setEnviando] = useState(false)
  const [segundos, setSegundos] = useState(0)
  const ditado = useDitado()
  const texto = editado ?? ditado.final
  const falou = modo === 'voz' && !!ditado.final

  useEffect(() => {
    if (!ditado.ouvindo) return
    const relogio = setInterval(() => setSegundos((s) => s + 1), 1000)
    return () => clearInterval(relogio)
  }, [ditado.ouvindo])

  function ouvir() {
    calar()
    setSegundos(0)
    ditado.comecar(texto)
    setEditado(null)
  }

  async function enviar(naoSei = false) {
    ditado.parar()
    calar()
    setEnviando(true)
    try {
      onResposta(await api.responderSimulado(sim.id, { texto: naoSei ? '' : texto, naoSei, falada: falou }))
    } catch (e) {
      onErro(e.message)
      setEnviando(false)
    }
  }

  return (
    <form className={`prep-responder${ditado.ouvindo ? ' ouvindo' : ''}`} onSubmit={(e) => { e.preventDefault(); enviar() }}>
      <div className="voz-cab">
        {ditado.ouvindo ? (
          <>
            <span className="voz-onda" aria-hidden="true">{[6, 14, 9, 18, 11, 16, 7].map((h, i) => <i key={i} style={{ height: h, animationDelay: `${i * 0.12}s` }} />)}</span>
            <strong>Ouvindo…</strong><span className="voz-tempo">{minutosESegundos(segundos)}</span>
          </>
        ) : <strong className="voz-titulo">Sua resposta</strong>}
        {temDitado && (
          <Seg rotulo="Como responder" valor={modo} onMudar={(m) => { ditado.parar(); setModo(m) }}
            opcoes={[['voz', <><Mic className="ic" aria-hidden="true" />Falar</>], ['texto', <><Keyboard className="ic" aria-hidden="true" />Digitar</>]]} />
        )}
      </div>

      {ditado.ouvindo ? (
        <p className="voz-texto" aria-live="polite">
          {ditado.final}
          {ditado.parcial && <span className="voz-parcial"> {ditado.parcial}</span>}
          {!ditado.final && !ditado.parcial && <span className="voz-parcial">Pode falar: as palavras aparecem aqui.</span>}
        </p>
      ) : (
        <textarea
          rows={4}
          value={texto}
          onChange={(e) => setEditado(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter' && e.ctrlKey && texto.trim()) { e.preventDefault(); enviar() } }}
          placeholder={modo === 'voz' ? 'Toque em "Falar a resposta". Depois, dá para corrigir o texto aqui antes de enviar.' : 'Responda como responderia na entrevista. Pode pensar em voz alta.'}
          aria-label="Sua resposta"
          disabled={enviando}
        />
      )}
      {ditado.erro && <p className="campo-dica erro" role="alert">{ditado.erro}</p>}

      <div className="prep-responder-acoes">
        <button type="button" className="link perigo" onClick={onDescartar} disabled={enviando}><Trash2 className="ic" aria-hidden="true" />Descartar</button>
        <span className="campo-dica">{modo === 'voz' ? 'Ao parar, corrija o texto se quiser.' : 'Ctrl+Enter envia.'} Sem nota agora: o feedback vem no fim.</span>
        <button type="button" className="btn sec" onClick={() => enviar(true)} disabled={enviando}>Não sei, próxima</button>
        {ditado.ouvindo ? (
          <button type="button" className="btn voz-parar" onClick={ditado.parar}><Square className="ic" aria-hidden="true" />Parar e revisar</button>
        ) : (
          <>
            {modo === 'voz' && (
              <button type="button" className={`btn${texto.trim() ? ' sec' : ''}`} onClick={ouvir} disabled={enviando}>
                <Mic className="ic" aria-hidden="true" />{texto.trim() ? 'Continuar falando' : 'Falar a resposta'}
              </button>
            )}
            {(modo === 'texto' || texto.trim()) && (
              <button type="submit" className="btn" disabled={enviando || !texto.trim()}>
                {enviando ? <><Pontos />Enviando…</> : <><Send className="ic" aria-hidden="true" />Responder</>}
              </button>
            )}
          </>
        )}
      </div>
    </form>
  )
}

/** O que funcionou e o que melhorar na entrevista como um todo (simulados antigos não têm). */
function AvaliacaoGeral({ geral }) {
  const fortes = geral?.fortes ?? []
  const melhorar = geral?.melhorar ?? []
  if (!fortes.length && !melhorar.length) return null
  return (
    <section className="bloco">
      <div className="bloco-cab"><div><h2>Avaliação geral</h2><p className="sub">A entrevista como um todo, do jeito que a entrevistadora contaria para a equipe.</p></div></div>
      <div className="sim-geral">
        {fortes.length > 0 && <div className="bom"><h3>O que funcionou</h3><ul>{fortes.map((p, i) => <li key={i}>{p}</li>)}</ul></div>}
        {melhorar.length > 0 && <div className="melhorar"><h3>Para melhorar</h3><ul>{melhorar.map((p, i) => <li key={i}>{p}</li>)}</ul></div>}
      </div>
    </section>
  )
}

function Feedback({ sim, rodadaAberta, onVoltar, onRodada }) {
  const f = sim.feedback
  return (
    <>
      <section className="bloco">
        <div className="kpis">
          <div className="kpi heroi"><strong>{f.boas} de {f.itens.length}</strong><span>respostas boas ou fortes</span></div>
          <div className="kpi"><strong>{f.para_estudar}</strong><span>para estudar</span></div>
          <div className="kpi"><strong>{f.cards}</strong><span>{f.cards === 1 ? 'card criado' : 'cards criados'}</span></div>
          <div className="kpi"><strong>{f.minutos} min</strong><span>de simulado</span></div>
        </div>
      </section>

      <AvaliacaoGeral geral={f.geral} />

      {f.itens.map((r) => (
        <article key={r.pergunta} className={`prep-retorno ${r.classe}`}>
          <p className="prep-retorno-n">Pergunta {r.pergunta}</p>
          <p className="prep-retorno-p">{r.enunciado}</p>
          <div className="veredito"><span className="nota-ia">{r.veredito}.</span> {r.resumo}</div>
          {r.faltou && <div className="explicacao"><strong>O que faltou:</strong> {r.faltou}</div>}
          {r.cards > 0 && (
            <p className="prep-retorno-cards"><Sparkles className="ic" aria-hidden="true" />Virou {plural(r.cards, 'card', 'cards')} em <b>{r.topico}</b></p>
          )}
        </article>
      ))}

      <div className="acoes">
        {rodadaAberta ? (
          <button className="btn grande" onClick={onRodada}><Play className="ic" aria-hidden="true" />Continuar a rodada</button>
        ) : f.cards > 0 && (
          <button className="btn grande" onClick={onRodada}><Zap className="ic" aria-hidden="true" />Começar uma rodada</button>
        )}
        <button className="btn sec grande" onClick={onVoltar}><MessagesSquare className="ic" aria-hidden="true" />Outro simulado</button>
      </div>
      {f.itens.some((r) => r.topico_id) && (
        <p className="campo-dica">As respostas contam no acerto e no nível dos assuntos; os cards novos entram nas próximas rodadas.</p>
      )}
    </>
  )
}
