import { useState } from 'react'
import { Map, Plus, RotateCcw, Sparkles } from 'lucide-react'
import { api } from '../api'
import { Ilus, Pontos } from './Pecas'

/** Trilha: a IA sugere tópicos para um objetivo; os escolhidos ganham aula e perguntas sozinhos. */
export default function Trilha({ onSalvo, onErro }) {
  const [objetivo, setObjetivo] = useState('')
  const [sugestao, setSugestao] = useState(null)
  const [marcados, setMarcados] = useState(new Set())
  const [carregando, setCarregando] = useState(false)
  const [salvando, setSalvando] = useState(false)

  async function sugerir(e) {
    e?.preventDefault()
    if (!objetivo.trim()) return
    setCarregando(true)
    try {
      const s = await api.sugerirTrilha(objetivo.trim())
      setSugestao(s)
      // quais vêm marcados o backend decide (it.sugerido)
      setMarcados(new Set(s.itens.map((it, i) => (it.sugerido ? i : null)).filter((i) => i !== null)))
    } catch (err) {
      onErro(err.message)
    } finally {
      setCarregando(false)
    }
  }

  function alternar(i) {
    setMarcados((m) => {
      const n = new Set(m)
      if (n.has(i)) n.delete(i)
      else n.add(i)
      return n
    })
  }

  async function salvar() {
    setSalvando(true)
    try {
      const itens = sugestao.itens.filter((_, i) => marcados.has(i)).map(({ nome, descricao }) => ({ nome, descricao }))
      await api.salvarTrilha(sugestao.area, sugestao.icone, itens)
      onSalvo()
    } catch (err) {
      onErro(err.message)
      setSalvando(false)
    }
  }

  return (
    <>
      <h1 className="titulo-pag"><Ilus nome="chapeu" className="titulo-ilus" />Montar uma trilha de estudos</h1>
      <p className="sub-pag">Diga o que você quer dominar e a IA traça o caminho, um tópico por vez.</p>
      <form className="novo-form" onSubmit={sugerir}>
        <label className="sr-only" htmlFor="objetivo-trilha">Área ou objetivo</label>
        <input
          id="objetivo-trilha"
          value={objetivo}
          onChange={(e) => setObjetivo(e.target.value)}
          placeholder="Ex.: Linux para o dia a dia, inglês para entrevistas"
          autoComplete="off"
          maxLength={300}
          autoFocus
        />
        <button className={`btn${sugestao ? ' sec' : ''}`} type="submit" disabled={carregando || !objetivo.trim()}>
          {sugestao ? <><RotateCcw className="ic" aria-hidden="true" />Sugerir outra</> : <><Map className="ic" aria-hidden="true" />Montar trilha</>}
        </button>
      </form>

      {carregando && <div className="carregando"><Pontos />A IA está montando a trilha…</div>}

      {sugestao && !carregando && (
        <>
          <article className="mapa-trilha">
            <Constelacao itens={sugestao.itens} marcados={marcados} />
            <div>
              <p className="mapa-area"><Sparkles className="ic" aria-hidden="true" />{sugestao.area}, {sugestao.itens.length} tópicos em ordem</p>
              <ol className="trilha-lista">
                {sugestao.itens.map((it, i) => (
                  <li key={`${it.nome}-${i}`}>
                    <label className={it.ja_existe ? 'ja' : ''}>
                      <input
                        type="checkbox"
                        checked={it.ja_existe || marcados.has(i)}
                        disabled={it.ja_existe}
                        onChange={() => alternar(i)}
                      />
                      <span className="num" aria-hidden="true">{i + 1}</span>
                      <span><strong>{it.nome}</strong><small>{it.ja_existe ? 'Já está nos seus conteúdos' : it.descricao}</small></span>
                    </label>
                  </li>
                ))}
              </ol>
            </div>
          </article>
          <div className="acoes">
            <button className="btn grande" onClick={salvar} disabled={!marcados.size || salvando}>
              <Plus className="ic" aria-hidden="true" />
              {marcados.size ? `Adicionar ${marcados.size} aos meus estudos` : 'Marque o que quer aprender'}
            </button>
          </div>
          <p className="campo-dica">A IA prepara a aula e as primeiras perguntas de cada tópico, e elas entram sozinhas na sua revisão.</p>
        </>
      )}
    </>
  )
}

// Posição de cada estrela (um tópico por estrela); trilhas maiores repetem o desenho deslocado.
const ESTRELAS = [[40, 200], [110, 130], [70, 60], [180, 40], [240, 120], [200, 200], [130, 215], [250, 40], [20, 110], [160, 110]]

/** A trilha como constelação: as estrelas marcadas brilham, as outras ficam apagadas. */
function Constelacao({ itens, marcados }) {
  const pontos = itens.map((_, i) => {
    const [x, y] = ESTRELAS[i % ESTRELAS.length]
    const volta = Math.floor(i / ESTRELAS.length) * 12
    return [x + volta, y - volta]
  })
  return (
    <svg viewBox="0 0 280 240" className="constelacao" aria-hidden="true">
      <polyline points={pontos.map((p) => p.join(' ')).join(' ')} fill="none" stroke="#F6DC97" strokeWidth="1.6" strokeDasharray="4 5" />
      {pontos.map(([x, y], i) => {
        const aceso = itens[i].ja_existe || marcados.has(i)
        return (
          <g key={i} opacity={aceso ? 1 : 0.45}>
            <circle cx={x} cy={y} r="15" fill="#E2AE4A" opacity=".18" />
            <path d={`M${x} ${y - 9} Q${x + 2} ${y - 2} ${x + 9} ${y} Q${x + 2} ${y + 2} ${x} ${y + 9} Q${x - 2} ${y + 2} ${x - 9} ${y} Q${x - 2} ${y - 2} ${x} ${y - 9}Z`} fill={aceso ? '#F6DC97' : '#E2AE4A'} />
            <text x={x + 13} y={y - 9} fontFamily="Fraunces Variable, serif" fontWeight="700" fontSize="13" fill="#F6DC97">{i + 1}</text>
          </g>
        )
      })}
      {[[200, 160], [20, 30], [150, 90], [260, 220], [100, 20]].map(([x, y]) => <circle key={`${x}-${y}`} cx={x} cy={y} r="1.4" fill="#fff" />)}
    </svg>
  )
}
