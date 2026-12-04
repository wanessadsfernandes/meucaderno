import { useState } from 'react'
import { Plus } from 'lucide-react'
import { api } from '../api'
import { Pontos } from './Pecas'

/** "Mais N perguntas novas": pede ao backend uma pergunta por tópico ainda não praticado hoje. */
export default function MaisPerguntas({ quantas, classe = 'btn', onMais, onErro }) {
  const [gerando, setGerando] = useState(false)

  async function pedir() {
    setGerando(true)
    try {
      const { cards } = await api.desafios(quantas)
      if (cards.length) onMais(cards)
      else onErro('Sem perguntas novas por agora: os tópicos que você praticou hoje ganham perguntas novas a partir de amanhã.')
    } catch (e) {
      onErro(e.message)
    } finally {
      setGerando(false)
    }
  }

  return (
    <button className={classe} onClick={pedir} disabled={gerando}>
      {gerando ? <><Pontos />Gerando perguntas…</>
        : <><Plus className="ic" aria-hidden="true" />{quantas === 1 ? 'Mais 1 pergunta nova' : `Mais ${quantas} perguntas novas`}</>}
    </button>
  )
}
