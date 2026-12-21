import { useCallback, useEffect, useRef, useState } from 'react'
import { ArrowLeft, BookOpen, Briefcase, ChartColumn, CircleAlert, List, Menu, MessageCircle, X } from 'lucide-react'
import { api } from './api'
import Conteudos from './components/Conteudos'
import Inicio from './components/Inicio'
import Sessao from './components/Sessao'
import Aula from './components/Aula'
import Trilha from './components/Trilha'
import Material from './components/Material'
import Fim from './components/Fim'
import Desempenho from './components/Desempenho'
import Chat from './components/Chat'
import Preparacao from './components/Preparacao'
import { Contador, Ilus } from './components/Pecas'

const hojePorExtenso = () =>
  new Date().toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' })

/** menuConta: o menu do login no canto da barra (null com o login desligado). */
export default function App({ menuConta }) {
  const [estado, setEstado] = useState(null)
  const [vista, setVista] = useState('hoje') // hoje | entrevista | desempenho
  const [tela, setTela] = useState({ tipo: 'inicio' })
  const [painel, setPainel] = useState('centro') // celular: conteudos | centro | chat
  const [gaveta, setGaveta] = useState(false) // tablet: conteúdos por cima
  const [cardAtual, setCardAtual] = useState(null)
  const [contagem, setContagem] = useState(null) // contador da sessão (novos + errados + revisões)
  const [aviso, setAviso] = useState(null)
  const [focarNovo, setFocarNovo] = useState(0)
  const rolagem = useRef(null)
  const chat = useRef(null)
  const conteudos = useRef(null)

  const carregarEstado = useCallback(async () => {
    try {
      setEstado(await api.estado())
    } catch (e) {
      setAviso(e.message)
    }
  }, [])

  useEffect(() => {
    api.estado().then(setEstado).catch((e) => setAviso(e.message))
  }, [])

  // Enquanto a IA prepara tópicos de uma trilha, relê o estado a cada 4 s.
  const preparando = estado?.topicos?.some((t) => t.preparando) ?? false
  useEffect(() => {
    if (!preparando) return
    const relogio = setInterval(carregarEstado, 4000)
    return () => clearInterval(relogio)
  }, [preparando, carregarEstado])

  useEffect(() => {
    const fechar = (e) => { if (e.key === 'Escape') setGaveta(false) }
    window.addEventListener('keydown', fechar)
    return () => window.removeEventListener('keydown', fechar)
  }, [])

  const irPara = useCallback((nova) => {
    setTela(nova)
    setVista('hoje')
    setPainel('centro')
    setGaveta(false)
    if (rolagem.current) rolagem.current.scrollTop = 0
  }, [])

  const voltarAoInicio = useCallback(() => {
    irPara({ tipo: 'inicio' })
    carregarEstado()
  }, [irPara, carregarEstado])

  // Aulas: assunto novo, tópico novo de uma trilha ou tópico já estudado.
  async function abrirAula(promessa, rotulo, topicoId = null) {
    setAviso(null)
    irPara({ tipo: 'aula', carregando: rotulo, topicoId })
    try {
      const dados = await promessa
      setTela((t) => (t.tipo === 'aula' && t.carregando === rotulo ? { tipo: 'aula', dados, topicoId: dados.id } : t))
      carregarEstado()
    } catch (e) {
      setAviso(e.message)
      setTela((t) => (t.tipo === 'aula' && t.carregando === rotulo ? { tipo: 'inicio' } : t))
    }
  }
  const aprender = (assunto) => abrirAula(api.aprender(assunto), assunto)
  const comecarTopico = (t) => abrirAula(api.comecarTopico(t.id), t.nome, t.id)
  const abrirTopico = (t) => abrirAula(api.topico(t.id), t.nome, t.id)

  // sessaoId agrupa as respostas desta revisão no histórico (sem randomUUID, fora de HTTPS/localhost, fica sem).
  const estudar = (opcoes = {}) => {
    setAviso(null)
    irPara({ tipo: 'sessao', chave: Date.now(), sessaoId: crypto.randomUUID?.() ?? null, ...opcoes })
  }

  const perguntarNoChat = useCallback((texto, enviar = false) => {
    setPainel('chat')
    setGaveta(false)
    chat.current?.perguntar(texto, enviar)
  }, [])

  // "Rever a teoria": a aula do tópico do card abre no painel da direita, sem sair do card.
  const abrirTeoria = useCallback(() => {
    setPainel('chat')
    setGaveta(false)
    chat.current?.abrirTeoria()
  }, [])

  const trocarVista = (v) => {
    setVista(v)
    setPainel('centro')
    if (rolagem.current) rolagem.current.scrollTop = 0
  }

  const novoAssunto = () => {
    irPara({ tipo: 'inicio' })
    setFocarNovo(Date.now())
  }

  // "Trocar" da revisão escolhida: volta ao início e mostra a lateral (gaveta, painel do celular) no modo de escolha.
  const trocarEscolha = () => {
    voltarAoInicio()
    setGaveta(true)
    setPainel('conteudos')
    conteudos.current?.escolher()
  }

  // Rodada e treino da preparação abrem na vista "hoje", mas voltam para a aba Entrevista.
  const rodada = (cards, c) => {
    const partes = [c.vencidas && `${c.vencidas} para revisar`, c.novas && `${c.novas} novas`, c.reforco && `${c.reforco} de reforço`]
    estudar({ cards, tipoSessao: 'preparacao', rotulo: `Entrevista · ${partes.filter(Boolean).join(', ')}`, volta: 'entrevista' })
  }
  const treinar = (topicoId) => estudar({ topicoId, tipoSessao: 'preparacao', volta: 'entrevista' })

  const sairDaSessao = () => {
    if (tela.volta !== 'entrevista') return voltarAoInicio()
    irPara({ tipo: 'inicio' })
    trocarVista('entrevista')
    carregarEstado()
  }
  // A rodada da preparação não tem a tela de fim: volta direto ao painel, que mostra a prontidão nova.
  const fimDaSessao = (resumo) => {
    if (tela.volta === 'entrevista') return sairDaSessao()
    irPara({ tipo: 'fim', resumo })
    carregarEstado()
  }

  const sequencia = estado?.sequencia ?? 0
  const faltam = estado?.faltam_entrevista
  const abaEntrevista = vista === 'entrevista' || (vista === 'hoje' && tela.volta === 'entrevista')
  // Toda tela ganha "Voltar", menos o início e a sessão (que tem o "Pausar").
  const temVoltar = tela.tipo !== 'inicio' && tela.tipo !== 'sessao'
  const topicoAberto = tela.tipo === 'aula' ? tela.topicoId : null
  const topicoCarregando = tela.tipo === 'aula' && tela.carregando ? tela.topicoId : null

  const quadroAviso = aviso && (
    <div className="aviso" role="alert">
      <CircleAlert className="ic" aria-hidden="true" />
      <p>{aviso}</p>
      <button onClick={() => setAviso(null)} aria-label="Fechar aviso"><X className="ic" /></button>
    </div>
  )

  return (
    <div className={`app${gaveta ? ' gaveta' : ''}`} data-painel={painel}>
      <Conteudos
        ref={conteudos}
        estado={estado}
        topicoAberto={topicoAberto}
        topicoCarregando={topicoCarregando}
        onAbrirTopico={abrirTopico}
        onComecar={comecarTopico}
        onNovo={novoAssunto}
        onTrilha={() => irPara({ tipo: 'trilha' })}
        onMaterial={() => irPara({ tipo: 'material' })}
        onRevisarEscolhida={(cards, escopo) => estudar({ cards, escopo })}
      />
      <div className="fundo-gaveta" onClick={() => setGaveta(false)} aria-hidden="true" />

      <main className="painel centro">
        <div className="barra-centro">
          <button className="btn sec abrir-conteudos" onClick={() => setGaveta(true)} style={{ padding: '7px 12px' }}>
            <Menu className="ic" aria-hidden="true" />Conteúdos
          </button>
          <div className="abas" role="tablist" aria-label="Vistas">
            <button className="aba" role="tab" aria-selected={vista === 'hoje' && !abaEntrevista}
              onClick={() => (tela.volta === 'entrevista' ? voltarAoInicio() : trocarVista('hoje'))}>
              <BookOpen className="ic" aria-hidden="true" />Estudar hoje
            </button>
            <button className="aba" role="tab" aria-selected={abaEntrevista} onClick={() => trocarVista('entrevista')}>
              <Briefcase className="ic" aria-hidden="true" />Entrevista
              {faltam != null && faltam >= 0 && <span className="aba-conta">{faltam === 0 ? 'hoje' : faltam === 1 ? '1 dia' : `${faltam} dias`}</span>}
            </button>
            <button className="aba" role="tab" aria-selected={vista === 'desempenho'} onClick={() => trocarVista('desempenho')}>
              <ChartColumn className="ic" aria-hidden="true" />Desempenho
            </button>
          </div>
          <div className="dia">
            <span className="data">{hojePorExtenso()}</span>
            {sequencia > 0 && (
              <span className="sequencia" title="Dias seguidos estudando">
                <Ilus nome="vela-mini" />{sequencia} {sequencia === 1 ? 'dia seguido' : 'dias seguidos'}
              </span>
            )}
            {menuConta}
          </div>
        </div>

        <div className="painel-rolagem" ref={rolagem}>
          {vista === 'hoje' ? (
            <div className="centro-inner" role="tabpanel">
              {quadroAviso}
              {temVoltar && (
                <button className="voltar" onClick={voltarAoInicio}>
                  <ArrowLeft className="ic" aria-hidden="true" />Voltar aos cards
                </button>
              )}
              {tela.tipo === 'inicio' && (
                <Inicio
                  estado={estado}
                  focar={focarNovo}
                  onAprender={aprender}
                  onMaterial={() => irPara({ tipo: 'material' })}
                  onEstudar={() => estudar({ desafios: true })}
                  onMais={(cards) => estudar({ cards })}
                  onErro={setAviso}
                />
              )}
              {tela.tipo === 'sessao' && (
                <Sessao
                  key={tela.chave}
                  sessaoId={tela.sessaoId}
                  topicoId={tela.topicoId}
                  cardsIniciais={tela.cards}
                  escopo={tela.escopo}
                  tipoSessao={tela.tipoSessao}
                  rotulo={tela.rotulo}
                  buscarDesafios={!!tela.desafios}
                  onCardAtual={setCardAtual}
                  onContagem={setContagem}
                  onSequencia={(sequencia) => setEstado((e) => (e ? { ...e, sequencia } : e))}
                  onDuvida={() => perguntarNoChat('Não entendi a resposta deste card. Pode explicar de outro jeito?')}
                  onTeoria={abrirTeoria}
                  onErro={setAviso}
                  onPausar={sairDaSessao}
                  onTrocar={trocarEscolha}
                  onFim={fimDaSessao}
                />
              )}
              {tela.tipo === 'aula' && (
                <Aula
                  tela={tela}
                  onPraticar={(id) => estudar({ topicoId: id })}
                  onExplicar={(t) => perguntarNoChat(`Explique "${t.nome}" de outro jeito, com outro exemplo.`, true)}
                  onExcluido={voltarAoInicio}
                  onErro={setAviso}
                />
              )}
              {tela.tipo === 'trilha' && (
                <Trilha onSalvo={voltarAoInicio} onErro={setAviso} />
              )}
              {tela.tipo === 'material' && (
                <Material estado={estado} onConcluir={voltarAoInicio} onMudou={carregarEstado} onErro={setAviso} />
              )}
              {tela.tipo === 'fim' && (
                <Fim
                  resumo={tela.resumo}
                  estado={estado}
                  onAprender={novoAssunto}
                  onMais={(cards) => estudar({ cards })}
                  onErro={setAviso}
                />
              )}
            </div>
          ) : vista === 'entrevista' ? (
            <div className="centro-inner" role="tabpanel">
              {quadroAviso}
              <Preparacao estado={estado} onRodada={rodada} onTreinar={treinar} onMudou={carregarEstado} onErro={setAviso} />
            </div>
          ) : (
            <Desempenho areas={estado?.areas ?? []} onReforcar={(id) => estudar({ topicoId: id })} />
          )}
        </div>
        {vista === 'hoje' && tela.tipo === 'sessao' && contagem && (
          // fora da área que rola: fica sempre visível no pé do painel
          <footer className="rodape-sessao"><Contador {...contagem} /></footer>
        )}
      </main>

      <Chat
        ref={chat}
        cardAtual={vista === 'hoje' && tela.tipo === 'sessao' ? cardAtual : null}
        onCardsCriados={carregarEstado}
        onErro={setAviso}
      />

      <nav className="nav-celular" aria-label="Navegação">
        <button onClick={() => setPainel('conteudos')} aria-current={painel === 'conteudos' ? 'page' : undefined}>
          <List className="ic" aria-hidden="true" />Conteúdos
        </button>
        <button onClick={() => setPainel('centro')} aria-current={painel === 'centro' ? 'page' : undefined}>
          <BookOpen className="ic" aria-hidden="true" />Estudar
        </button>
        <button onClick={() => setPainel('chat')} aria-current={painel === 'chat' ? 'page' : undefined}>
          <MessageCircle className="ic" aria-hidden="true" />Perguntar
        </button>
      </nav>
    </div>
  )
}
