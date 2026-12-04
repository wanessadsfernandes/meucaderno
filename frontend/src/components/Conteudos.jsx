import { useState } from 'react'
import { ChevronDown, FileText, Map, Plus } from 'lucide-react'
import { corDaArea } from '../util'
import { IconeArea, Ilus, Nivel } from './Pecas'

/** Painel da esquerda: atalhos (trilha, material) e os tópicos por área.
 *  Em que lista cada tópico entra (t.lista) o backend decide; um tópico "novo" que falhou ao preparar tenta de novo no clique. */
export default function Conteudos({ estado, topicoAberto, topicoCarregando, onAbrirTopico, onComecar, onNovo, onTrilha, onMaterial }) {
  const [verDominados, setVerDominados] = useState(false)
  const areas = estado?.areas ?? []
  const topicos = estado?.topicos ?? []
  const emEstudo = topicos.filter((t) => t.lista === 'estudando')
  const dominados = topicos.filter((t) => t.lista === 'dominados')

  function grupos(lista) {
    return areas.map((a) => {
      const daArea = lista.filter((t) => t.area_id === a.id)
      if (!daArea.length) return null
      return (
        <div className="area" key={a.id} style={{ '--cor': corDaArea(a.slot) }}>
          <div className="area-cab">
            <span className="icone-area"><IconeArea nome={a.icone} /></span>{a.nome}
          </div>
          {daArea.map((t) => {
            const novo = t.status === 'fila'
            const preparando = novo && t.preparando
            return (
              <button
                key={t.id}
                className="topico"
                aria-current={topicoAberto === t.id ? 'true' : undefined}
                disabled={preparando || topicoCarregando === t.id}
                onClick={() => (novo ? onComecar(t) : onAbrirTopico(t))}
                title={preparando ? 'A IA está escrevendo a aula e as primeiras perguntas'
                  : novo ? 'Começar: a IA escreve a aula e as primeiras perguntas'
                    : t.devidos ? `${t.devidos} para revisar hoje` : undefined}
              >
                <span className="nome">{t.nome}</span>
                {preparando ? <span className="preparando">preparando</span>
                  : novo ? <span className="selo novo">novo</span>
                    : <Nivel n={t.nivel} />}
              </button>
            )
          })}
        </div>
      )
    })
  }

  return (
    <aside className="painel conteudos" aria-label="Meus conteúdos">
      <div className="painel-rolagem">
        <p className="marca-app">
          <Ilus nome="lua-marca" className="selo-app" />meu caderno
        </p>

        <div className="atalhos">
          <button className="btn-trilha" onClick={onTrilha}><Map className="ic" aria-hidden="true" />Montar uma trilha de estudos</button>
          <button className="btn-trilha" onClick={onMaterial}><FileText className="ic" aria-hidden="true" />Criar cards de um material</button>
        </div>

        <div className="titulo-sec">
          Estudando
          <button className="btn-mini" onClick={onNovo}><Plus className="ic" aria-hidden="true" />Novo</button>
        </div>

        {estado && topicos.length === 0 && (
          <p className="conteudos-vazio">Nada por aqui ainda. Escreva um assunto no centro e a IA monta a primeira aula.</p>
        )}
        {estado && topicos.length > 0 && emEstudo.length === 0 && (
          <p className="conteudos-vazio">Você domina tudo o que está estudando. Que tal um assunto novo?</p>
        )}

        {grupos(emEstudo)}

        {dominados.length > 0 && (
          <>
            <button className="ver-dominados" aria-expanded={verDominados} onClick={() => setVerDominados((v) => !v)}>
              <Ilus nome="cristal-mini" className="mini-cristal" />
              {dominados.length} {dominados.length === 1 ? 'dominado' : 'dominados'}
              <span className="seta"><ChevronDown className="ic" aria-hidden="true" /></span>
            </button>
            {verDominados && <div className="lista-dominados">{grupos(dominados)}</div>}
          </>
        )}
      </div>
      <Ilus nome="jardim" className="jardim" />
    </aside>
  )
}
