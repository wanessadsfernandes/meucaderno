import { useCallback, useEffect, useState } from 'react'
import { CalendarDays, Pencil } from 'lucide-react'
import { api } from '../api'
import { diaPorExtenso } from '../util'
import { Pontos, Seg } from './Pecas'
import PreparacaoNova from './PreparacaoNova'
import PreparacaoEditar from './PreparacaoEditar'
import PreparacaoGeral from './PreparacaoGeral'
import PreparacaoMateriais from './PreparacaoMateriais'
import PreparacoesAnteriores from './PreparacoesAnteriores'
import AnalisePreparacao from './AnalisePreparacao'
import Simulado from './Simulado'

function prazo(faltam) {
  if (faltam > 1) return `faltam ${faltam} dias`
  if (faltam === 1) return 'é amanhã'
  if (faltam === 0) return 'é hoje'
  return 'já passou'
}

/** Aba Entrevista: sem preparação ativa, a tela de criar e as anteriores; com ela, visão geral, materiais e
 *  simulado. A análise de uma preparação encerrada fica por cima de tudo, até ser fechada.
 *  onRodada(cards, composicao) abre a revisão; onTreinar(id) a prática de um assunto. */
export default function Preparacao({ estado, onRodada, onTreinar, onMudou, onErro }) {
  const [painel, setPainel] = useState(undefined) // undefined: carregando; null: sem preparação
  const [vista, setVista] = useState('geral')
  const [editando, setEditando] = useState(false)
  const [abrindoRodada, setAbrindoRodada] = useState(false)
  const [analise, setAnalise] = useState(null) // { dados, nova }; nova: logo depois de encerrar

  const carregar = useCallback(async () => {
    try {
      setPainel((await api.preparacao()).preparacao)
    } catch (e) {
      onErro(e.message)
    }
  }, [onErro])

  useEffect(() => {
    api.preparacao().then((r) => setPainel(r.preparacao)).catch((e) => onErro(e.message))
  }, [onErro])

  // Enquanto a IA escreve aulas e perguntas, relê o painel a cada 4 s.
  const preparando = painel?.assuntos.some((a) => a.preparando) ?? false
  useEffect(() => {
    if (!preparando) return
    const relogio = setInterval(carregar, 4000)
    return () => clearInterval(relogio)
  }, [preparando, carregar])

  const mudou = useCallback(() => {
    carregar()
    onMudou()
  }, [carregar, onMudou])

  function encerrada(dados) {
    setAnalise({ dados, nova: true })
    mudou()
  }

  async function abrirAnalise(id) {
    try {
      setAnalise({ dados: await api.analisePreparacao(id), nova: false })
    } catch (e) {
      onErro(e.message)
    }
  }

  async function comecarRodada(soFracos = false) {
    setAbrindoRodada(true)
    try {
      const { cards, composicao } = await api.rodada(soFracos)
      if (cards.length) onRodada(cards, composicao)
      else onErro('Nenhuma pergunta pronta agora. Se a IA está escrevendo perguntas novas, espere alguns segundos.')
    } catch (e) {
      onErro(e.message)
    } finally {
      setAbrindoRodada(false)
    }
  }

  const telaAnalise = analise && <AnalisePreparacao analise={analise.dados} nova={analise.nova} onFechar={() => setAnalise(null)} />
  if (painel === null) {
    // Só escondidos enquanto a análise está aberta: voltar não perde o que foi digitado nem os assuntos sugeridos.
    return (
      <>
        {telaAnalise}
        <div hidden={!!analise}>
          <PreparacaoNova estado={estado} onCriada={mudou} onErro={onErro} />
          <PreparacoesAnteriores onAbrir={abrirAnalise} onErro={onErro} />
        </div>
      </>
    )
  }
  if (telaAnalise) return telaAnalise
  if (painel === undefined) return <div className="carregando"><Pontos />Carregando a preparação…</div>
  if (editando) {
    const fechar = () => setEditando(false)
    return <PreparacaoEditar painel={painel} onSalvo={() => { fechar(); mudou() }} onCancelar={fechar} onErro={onErro} />
  }

  return (
    <>
      <div className="painel-topo">
        <div>
          <p className="prep-prazo">
            <CalendarDays className="ic" aria-hidden="true" />
            Entrevista{painel.empresa && ` na ${painel.empresa}`} em {diaPorExtenso(painel.data_entrevista)} · {prazo(painel.faltam)}
          </p>
          <h1 className="prep-titulo">
            {painel.vaga}
            <button className="btn-mini escuro" onClick={() => setEditando(true)} title="Editar vaga, empresa, data e descrição">
              <Pencil className="ic" aria-hidden="true" />Editar
            </button>
          </h1>
        </div>
        <Seg rotulo="Vista da preparação" valor={vista} onMudar={setVista}
          opcoes={[['geral', 'Visão geral'], ['materiais', 'Materiais'], ['simulado', 'Simulado']]} />
      </div>
      {vista === 'geral' && (
        <PreparacaoGeral painel={painel} estado={estado} abrindoRodada={abrindoRodada} onRodada={comecarRodada}
          onTreinar={onTreinar} onMudou={mudou} onEncerrada={encerrada} onErro={onErro} />
      )}
      {vista === 'materiais' && <PreparacaoMateriais painel={painel} onMudou={mudou} onErro={onErro} />}
      {vista === 'simulado' && (
        <Simulado aberto={painel.simulado_aberto} feitos={painel.simulados} empresa={painel.empresa} onMudou={carregar}
          rodadaAberta={Boolean(painel.rodada_aberta)} onRodada={() => comecarRodada()} onErro={onErro} />
      )}
    </>
  )
}
