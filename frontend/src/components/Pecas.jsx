import { useEffect, useRef } from 'react'
import { BookOpen, Cloud, Code, Database, Languages, Network, Shield, Terminal } from 'lucide-react'
import { NOME_NIVEL } from '../util'
import { SVG } from '../ilustracoes'

const ICONES_AREA = {
  idioma: Languages, redes: Network, banco: Database, terminal: Terminal,
  codigo: Code, seguranca: Shield, nuvem: Cloud, livro: BookOpen,
}

export function IconeArea({ nome }) {
  const Icone = ICONES_AREA[nome] || BookOpen
  return <Icone className="ic" aria-hidden="true" />
}

export function Nivel({ n }) {
  return (
    <span className="nivel" role="img" aria-label={`nível ${n} de 5`} title={`Nível ${n}: ${NOME_NIVEL[n]}`}>
      {[1, 2, 3, 4, 5].map((i) => <i key={i} className={i <= n ? 'on' : ''} />)}
    </span>
  )
}

/** Ilustração decorativa pelo nome (SVG fixo de ilustracoes.js; aria-hidden). */
export function Ilus({ nome, className = '' }) {
  return <span className={`ilus ${className}`} aria-hidden="true" dangerouslySetInnerHTML={{ __html: SVG[nome] ?? '' }} />
}

/** Os cantos dourados de uma carta (os dois de cima, ou os quatro). */
export function Cantos({ quantos = 4 }) {
  return ['c1', 'c2', 'c3', 'c4'].slice(0, quantos).map((c) => <Ilus key={c} nome="canto" className={`canto ${c}`} />)
}

/** Caixa de marcar com o estado "parcial" (área com só alguns tópicos marcados). */
export function Caixa({ marcado, parcial = false, ...resto }) {
  const ref = useRef(null)
  useEffect(() => { ref.current.indeterminate = parcial }, [parcial])
  return <input ref={ref} type="checkbox" checked={marcado} {...resto} />
}

export function Pontos() {
  return <span className="pontos" aria-hidden="true"><i /><i /><i /></span>
}

const ETAPAS = [
  { etapa: 'novo', classe: 'c-novo', nome: 'novos', dica: 'Cards novos' },
  { etapa: 'aprendendo', classe: 'c-erro', nome: 'errados', dica: 'Cards errados ou em aprendizagem: voltam ainda hoje' },
  { etapa: 'revisao', classe: 'c-rev', nome: 'revisões', dica: 'Cards já estudados que vencem hoje' },
]

/** O que falta na sessão, como no Anki: novos + errados + revisões; a etapa do card da tela fica sublinhada. */
export function Contador({ novo, aprendendo, revisao, etapa }) {
  const n = { novo, aprendendo, revisao }
  const atual = ETAPAS.find((e) => e.etapa === etapa)
  const leitura = `Faltam ${novo} ${novo === 1 ? 'card novo' : 'cards novos'}, ${aprendendo} ${aprendendo === 1 ? 'errado' : 'errados'} e ${revisao} ${revisao === 1 ? 'revisão' : 'revisões'}.${atual ? ` Este card é de ${atual.nome}.` : ''}`
  return (
    <p className="contador" aria-label={leitura}>
      {ETAPAS.map((e, i) => (
        <span key={e.etapa} className="contador-item">
          {i > 0 && <span className="mais" aria-hidden="true">+</span>}
          <span className={`${e.classe}${e.etapa === etapa ? ' atual' : ''}`} title={e.dica}><b>{n[e.etapa]}</b>{e.nome}</span>
        </span>
      ))}
    </p>
  )
}

/** O que foi bem e o que melhorar, lado a lado; a lista vazia não aparece. */
export function FortesEMelhorar({ fortes, melhorar, tituloFortes }) {
  return (
    <div className="sim-geral">
      {fortes.length > 0 && <div className="bom"><h3>{tituloFortes}</h3><ul>{fortes.map((p, i) => <li key={i}>{p}</li>)}</ul></div>}
      {melhorar.length > 0 && <div className="melhorar"><h3>Para melhorar</h3><ul>{melhorar.map((p, i) => <li key={i}>{p}</li>)}</ul></div>}
    </div>
  )
}

/** Grupo de botões em que só um fica marcado (quantidade, nível, quando...). */
export function Seg({ rotulo, opcoes, valor, onMudar }) {
  return (
    <div className="seg" role="group" aria-label={rotulo}>
      {opcoes.map(([v, texto]) => (
        <button key={v} type="button" aria-pressed={v === valor} onClick={() => onMudar(v)}>{texto}</button>
      ))}
    </div>
  )
}
