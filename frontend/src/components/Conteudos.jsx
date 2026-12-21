import { useImperativeHandle, useMemo, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { Briefcase, ChevronDown, FileText, ListChecks, Map, Plus } from 'lucide-react'
import { corDaArea } from '../util'
import { Bandeja } from './Escolha'
import { Caixa, IconeArea, Ilus, Nivel } from './Pecas'

// O botão que abre o modo de escolha some; o foco vai para o cabeçalho que entra no lugar.
const focar = (el) => el?.focus()

/** Painel da esquerda: atalhos (escolher o que revisar, trilha, material) e os tópicos por área.
 *  Em que lista cada tópico entra (t.lista) e se dá para marcá-lo (t.escolhivel) o backend decide;
 *  um tópico "novo" que falhou ao preparar tenta de novo no clique.
 *  No modo de escolha, os tópicos viram caixas de marcar e a bandeja do pé começa a revisão escolhida. */
export default function Conteudos({ ref, estado, topicoAberto, topicoCarregando, onAbrirTopico, onComecar, onNovo, onTrilha, onMaterial, onRevisarEscolhida }) {
  const [verDominados, setVerDominados] = useState(false)
  const [escolhendo, setEscolhendo] = useState(false)
  const [marcados, setMarcados] = useState(() => new Set())
  const [quais, setQuais] = useState('erro')
  const atalho = useRef(null)
  useImperativeHandle(ref, () => ({ escolher: () => setEscolhendo(true) }), [])

  const areas = estado?.areas ?? []
  const topicos = estado?.topicos ?? []
  const emEstudo = topicos.filter((t) => t.lista === 'estudando')
  const dominados = topicos.filter((t) => t.lista === 'dominados')
  const escolhidos = useMemo(
    () => (estado?.topicos ?? []).filter((t) => t.escolhivel && marcados.has(t.id)),
    [estado?.topicos, marcados],
  )

  // Marca os ids; se já estavam todos marcados, desmarca (vale para um tópico ou uma área inteira).
  const marcar = (ids) => setMarcados((m) => {
    const todos = ids.every((id) => m.has(id))
    const novo = new Set(m)
    for (const id of ids) {
      if (todos) novo.delete(id)
      else novo.add(id)
    }
    return novo
  })

  function cancelar() {
    flushSync(() => setEscolhendo(false))
    atalho.current?.focus()
  }

  function revisar(cards) {
    setEscolhendo(false)
    onRevisarEscolhida(cards, { nomes: escolhidos.map((t) => t.nome), quais })
  }

  function cabecalhoDaArea(a, daArea, secao) {
    const icone = <span className="icone-area"><IconeArea nome={a.icone} /></span>
    if (!escolhendo) return <div className="area-cab">{icone}{a.nome}</div>
    const ids = daArea.filter((t) => t.escolhivel).map((t) => t.id)
    const quantos = ids.filter((id) => marcados.has(id)).length
    return (
      <label className="area-cab esc-area-lateral">
        <Caixa marcado={quantos > 0 && quantos === ids.length} parcial={quantos > 0 && quantos < ids.length}
          onChange={() => marcar(ids)} disabled={!ids.length} />
        {icone}<span className="sr-only">Todos de </span>{a.nome}<span className="sr-only"> em {secao}</span>
      </label>
    )
  }

  function topicoMarcavel(t) {
    return (
      <label key={t.id} className={`topico esc-topico-lateral${t.escolhivel ? '' : ' nao-estudado'}`}
        title={t.escolhivel ? undefined : 'Nenhum card estudado ainda'}>
        <Caixa marcado={t.escolhivel && marcados.has(t.id)} onChange={() => marcar([t.id])} disabled={!t.escolhivel} />
        <span className="nome">{t.nome}</span>
        {!t.escolhivel ? <span className="esc-sem">não estudado</span>
          : t.devidos > 0 ? <span className="devidos">{t.devidos}<span className="sr-only"> para hoje</span></span>
            : <Nivel n={t.nivel} />}
      </label>
    )
  }

  function grupos(lista, secao) {
    return areas.map((a) => {
      const daArea = lista.filter((t) => t.area_id === a.id)
      if (!daArea.length) return null
      return (
        <div className="area" key={a.id} style={{ '--cor': corDaArea(a.slot) }}>
          {cabecalhoDaArea(a, daArea, secao)}
          {daArea.map((t) => {
            if (escolhendo) return topicoMarcavel(t)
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
                {t.entrevista && <span className="prep-marca" title="Faz parte da preparação para a entrevista"><Briefcase className="ic" aria-hidden="true" /></span>}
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

        {escolhendo ? (
          <div className="esc-lateral-cab" ref={focar} tabIndex={-1}>
            <div>
              <strong>O que revisar agora?</strong>
              <span>Marque tópicos ou uma área inteira.</span>
            </div>
            <button className="btn-mini" onClick={cancelar}>Cancelar</button>
          </div>
        ) : (
          <div className="atalhos">
            {topicos.some((t) => t.escolhivel) && (
              <button ref={atalho} className="btn-trilha destaque" onClick={() => setEscolhendo(true)}>
                <ListChecks className="ic" aria-hidden="true" />Escolher o que revisar
              </button>
            )}
            <button className="btn-trilha" onClick={onTrilha}><Map className="ic" aria-hidden="true" />Montar uma trilha de estudos</button>
            <button className="btn-trilha" onClick={onMaterial}><FileText className="ic" aria-hidden="true" />Criar cards de um material</button>
          </div>
        )}

        <div className="titulo-sec">
          Estudando
          {!escolhendo && <button className="btn-mini" onClick={onNovo}><Plus className="ic" aria-hidden="true" />Novo</button>}
        </div>

        {estado && topicos.length === 0 && (
          <p className="conteudos-vazio">Nada por aqui ainda. Escreva um assunto no centro e a IA monta a primeira aula.</p>
        )}
        {estado && topicos.length > 0 && emEstudo.length === 0 && (
          <p className="conteudos-vazio">Você domina tudo o que está estudando. Que tal um assunto novo?</p>
        )}

        {grupos(emEstudo, 'Estudando')}

        {dominados.length > 0 && escolhendo && (
          <>
            <div className="titulo-sec esc-dominados">Dominados</div>
            {grupos(dominados, 'Dominados')}
          </>
        )}
        {dominados.length > 0 && !escolhendo && (
          <>
            <button className="ver-dominados" aria-expanded={verDominados} onClick={() => setVerDominados((v) => !v)}>
              <Ilus nome="cristal-mini" className="mini-cristal" />
              {dominados.length} {dominados.length === 1 ? 'dominado' : 'dominados'}
              <span className="seta"><ChevronDown className="ic" aria-hidden="true" /></span>
            </button>
            {verDominados && <div className="lista-dominados">{grupos(dominados, 'Dominados')}</div>}
          </>
        )}
      </div>
      {escolhendo
        ? <Bandeja topicos={escolhidos} quais={quais} onQuais={setQuais} onComecar={revisar} />
        : <Ilus nome="jardim" className="jardim" />}
    </aside>
  )
}
