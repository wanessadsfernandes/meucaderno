import { useEffect, useState } from 'react'
import { ArrowRight, ListChecks } from 'lucide-react'
import { api } from '../api'
import { plural } from '../util'

// Quais cards entram: quem escolhe os cards de cada opção é o backend; aqui ficam só os textos.
const QUAIS = [
  { id: 'hoje', curto: 'de hoje', selo: 'os que vencem hoje', dica: 'Os que vencem hoje: adianta uma parte da revisão do dia.', vazio: 'Nada desses tópicos vence hoje.' },
  { id: 'erro', curto: 'mais erro', selo: 'os que eu mais erro', dica: 'Os que você mais erra: errados ou difíceis de lembrar.', vazio: 'Você ainda não errou cards desses tópicos.' },
  { id: 'todos', curto: 'todos', selo: 'todos, embaralhados', dica: 'Todos, embaralhados: inclusive os que só voltariam daqui a alguns dias.', vazio: 'Esses tópicos ainda não têm cards estudados.' },
]

/** Pé da lateral no modo de escolha: quais cards, quantos são (o backend conta) e o botão de começar. */
export function Bandeja({ topicos, quais, onQuais, onComecar }) {
  // { total, minutos } ou { erro }, junto com a seleção (topicos, quais) a que se refere.
  const [contagem, setContagem] = useState(null)
  const [abrindo, setAbrindo] = useState(false)
  const opcao = QUAIS.find((q) => q.id === quais)

  useEffect(() => {
    if (!topicos.length) return
    let valendo = true // descarta a resposta de uma seleção que já mudou
    api.previaEscolhida(topicos.map((t) => t.id), quais)
      .then((p) => { if (valendo) setContagem({ ...p, topicos, quais }) })
      .catch((e) => { if (valendo) setContagem({ erro: e.message, topicos, quais }) })
    return () => { valendo = false }
  }, [topicos, quais])

  // A contagem de outra seleção não vale: até a nova chegar, o botão fica em "Contando".
  const previa = contagem?.topicos === topicos && contagem?.quais === quais ? contagem : null

  async function comecar() {
    setAbrindo(true)
    try {
      const { cards } = await api.sessaoEscolhida(topicos.map((t) => t.id), quais)
      if (cards.length) onComecar(cards)
      else setContagem({ total: 0, topicos, quais }) // os cards mudaram desde a prévia
    } catch (e) {
      setContagem({ erro: e.message, topicos, quais })
    } finally {
      setAbrindo(false)
    }
  }

  // Setas trocam a opção, como num grupo de rádios.
  function teclar(e) {
    const passo = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key]
    if (!passo) return
    e.preventDefault()
    const i = (QUAIS.indexOf(opcao) + passo + QUAIS.length) % QUAIS.length
    onQuais(QUAIS[i].id)
    e.currentTarget.children[i].focus()
  }

  const total = topicos.length ? (previa?.total ?? 0) : 0
  // Texto do botão e da linha de baixo.
  function textos() {
    if (!topicos.length) return ['Marque um tópico', 'Nada marcado ainda']
    const quantos = plural(topicos.length, 'tópico', 'tópicos')
    if (!previa) return ['Contando os cards…', quantos]
    if (previa.erro) return ['Revisar', previa.erro]
    if (!total) return ['Nenhum card', opcao.vazio]
    return [`Revisar ${plural(total, 'card', 'cards')}`, `${quantos} · uns ${previa.minutos} minutos`]
  }
  const [botao, linha] = textos()

  return (
    <div className="esc-bandeja">
      <div className="esc-seg" role="radiogroup" aria-label="Quais cards" onKeyDown={teclar}>
        {QUAIS.map((q) => (
          <button key={q.id} role="radio" aria-checked={q.id === quais} tabIndex={q.id === quais ? 0 : -1}
            title={q.dica} onClick={() => onQuais(q.id)}>{q.curto}</button>
        ))}
      </div>
      <button className="btn esc-revisar" disabled={!total || abrindo} onClick={comecar}>
        {botao}<ArrowRight className="ic" aria-hidden="true" />
      </button>
      <small aria-live="polite">
        {total > 0 && <span className="sr-only">{plural(total, 'card', 'cards')} · </span>}{linha}
      </small>
    </div>
  )
}

/** Selo acima do card na revisão escolhida: o que entrou e o "Trocar". */
export function Escopo({ nomes, quais, onTrocar }) {
  const curtos = nomes.length <= 2 ? nomes.join(' e ') : `${nomes[0]}, ${nomes[1]} e mais ${nomes.length - 2}`
  return (
    <p className="escopo">
      <ListChecks className="ic" aria-hidden="true" />
      <span>Revisão escolhida: <strong>{curtos}</strong> · {QUAIS.find((q) => q.id === quais).selo}</span>
      <button className="link" onClick={onTrocar}>Trocar</button>
    </p>
  )
}
