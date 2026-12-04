import { useState } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { RotateCcw, Sparkles, Target } from 'lucide-react'
import { api } from '../api'
import { corDaArea, NOME_NIVEL, plural } from '../util'
import { Cantos, IconeArea, Nivel, Pontos } from './Pecas'

/** Mini-aula de um tópico (assunto novo, vindo de uma trilha ou já estudado) e o atalho para praticar. */
export default function Aula({ tela, onPraticar, onExplicar, onExcluido, onErro }) {
  const [excluindo, setExcluindo] = useState(false)

  if (tela.carregando) {
    return (
      <article className="ficha aula">
        <div className="ficha-cab">
          <div className="ficha-assunto"><div><small>Assunto novo</small><strong>{tela.carregando}</strong></div></div>
        </div>
        <div className="carregando"><Pontos />A IA está escrevendo uma aula curta e as primeiras perguntas. Leva uns 30 segundos.</div>
      </article>
    )
  }

  const t = tela.dados
  const cor = corDaArea(t.slot)
  const recemCriada = t.primeira_aula // o backend diz se é a primeira aula do tópico

  async function excluir() {
    if (!window.confirm(`Remover "${t.nome}" e os ${t.cards} cards dele? Isso não pode ser desfeito.`)) return
    setExcluindo(true)
    try {
      await api.excluirTopico(t.id)
      onExcluido()
    } catch (e) {
      onErro(e.message)
      setExcluindo(false)
    }
  }

  return (
    <article className="ficha aula" style={{ '--cor': cor }}>
      <Cantos quantos={2} />
      <div className="ficha-cab">
        <div className="ficha-assunto">
          <span className="icone-area"><IconeArea nome={t.icone} /></span>
          <strong>{t.area}{recemCriada ? ', assunto novo' : ''}</strong>
        </div>
        <div className="ficha-dir">
          {recemCriada && <span className="selo novo"><Sparkles className="ic" aria-hidden="true" /> Primeira aula</span>}
          <Nivel n={t.nivel} />
        </div>
      </div>

      {t.aula ? (
        <div className="md">
          <h2 className="titulo-aula">{t.nome}</h2>
          <ReactMarkdown remarkPlugins={[remarkGfm]}>{t.aula}</ReactMarkdown>
        </div>
      ) : (
        <p style={{ paddingTop: 'var(--pauta)', margin: 0 }}>
          Este tópico veio das suas perguntas no chat, por isso ainda não tem aula.
        </p>
      )}

      <div className="acoes">
        {t.praticar > 0 && (
          <button className="btn" onClick={() => onPraticar(t.id)}>
            <Target className="ic" aria-hidden="true" />Praticar {plural(t.praticar, 'pergunta', 'perguntas')}
          </button>
        )}
        <button className="btn sec" onClick={() => onExplicar(t)}><RotateCcw className="ic" aria-hidden="true" />Explicar de outro jeito</button>
      </div>
      <div className="aula-rodape">
        <p className="atalho" style={{ margin: 0 }}>
          Nível {t.nivel}: {NOME_NIVEL[t.nivel]}. Os cards já entram na sua revisão diária; dúvidas vão no chat ao lado.
        </p>
        <button className="link perigo" onClick={excluir} disabled={excluindo}>Remover tópico</button>
      </div>
    </article>
  )
}
