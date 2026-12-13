import { useCallback, useEffect, useRef, useState } from 'react'
import { ArrowLeft, KeyRound, LogOut, MonitorSmartphone, ShieldAlert, Smartphone, Tablet, UserRound } from 'lucide-react'
import { acesso } from '../api'
import { CampoSenha, Erro } from './CamposLogin'

const TIPOS = {
  computador: { Icone: MonitorSmartphone, nome: 'Computador', este: 'Este computador' },
  celular: { Icone: Smartphone, nome: 'Celular', este: 'Este celular' },
  tablet: { Icone: Tablet, nome: 'Tablet', este: 'Este tablet' },
}

/** "agora", "hoje, 14:05", "ontem, 21:40" ou "3 de dez., 21:40". */
function quando(iso, agora = new Date()) {
  const d = new Date(iso)
  if (agora - d < 2 * 60 * 1000) return 'agora'
  const hora = d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  const ontem = new Date(agora)
  ontem.setDate(agora.getDate() - 1)
  if (d.toDateString() === agora.toDateString()) return `hoje, ${hora}`
  if (d.toDateString() === ontem.toDateString()) return `ontem, ${hora}`
  return `${d.toLocaleDateString('pt-BR', { day: 'numeric', month: 'short' })}, ${hora}`
}

/** Menu da conta no canto da barra: trocar a senha, ver e desconectar aparelhos, sair. */
export default function MenuConta({ onSaiu }) {
  const [aberto, setAberto] = useState(false)
  const [vista, setVista] = useState('menu') // menu | aparelhos | senha
  const [aparelhos, setAparelhos] = useState(null)
  const [aviso, setAviso] = useState(null) // { texto, erro }
  const caixa = useRef(null)
  const botao = useRef(null)

  const carregarAparelhos = useCallback(() =>
    acesso.aparelhos().then((d) => setAparelhos(d.aparelhos), (e) => setAviso({ texto: e.message, erro: true })), [])

  useEffect(() => {
    if (!aberto) return
    carregarAparelhos()
    const clicouFora = (e) => { if (!caixa.current?.contains(e.target)) setAberto(false) }
    const esc = (e) => {
      if (e.key !== 'Escape') return
      setAberto(false)
      botao.current?.focus()
    }
    document.addEventListener('pointerdown', clicouFora)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('pointerdown', clicouFora)
      document.removeEventListener('keydown', esc)
    }
  }, [aberto, carregarAparelhos])

  function alternar() {
    setAberto((a) => !a)
    setVista('menu')
    setAviso(null)
  }

  async function executar(acao) {
    setAviso(null)
    try {
      await acao()
    } catch (e) {
      setAviso({ texto: e.message, erro: true })
    }
  }

  const sair = () => executar(async () => { await acesso.sair(); onSaiu() })
  const sairDeTodos = () => executar(async () => { await acesso.sairDeTodos(); onSaiu() })
  const desconectar = (id) => executar(async () => { await acesso.desconectar(id); await carregarAparelhos() })

  function senhaTrocada() {
    setVista('menu')
    setAviso({ texto: 'Senha trocada. Os outros aparelhos saíram.' })
    carregarAparelhos()
  }

  return (
    <div className="conta" ref={caixa}>
      <button ref={botao} className="conta-btn" aria-expanded={aberto} aria-controls="menu-conta" onClick={alternar} aria-label="Sua conta">
        <UserRound className="ic" aria-hidden="true" />
      </button>
      {aberto && (
        <div className="menu-conta" id="menu-conta" role="group" aria-label="Sua conta">
          {aviso && (aviso.erro ? <Erro>{aviso.texto}</Erro> : <p className="menu-ok" role="status">{aviso.texto}</p>)}
          {vista === 'menu' && (
            <>
              <div className="menu-cab">
                <strong>Seu caderno</strong>
                <span>Protegido por senha</span>
              </div>
              <button onClick={() => setVista('senha')} autoFocus><KeyRound className="ic" aria-hidden="true" />Trocar senha</button>
              <button onClick={() => setVista('aparelhos')}>
                <MonitorSmartphone className="ic" aria-hidden="true" />Aparelhos conectados
                {aparelhos && <span className="menu-num">{aparelhos.length}</span>}
              </button>
              <button onClick={sair}><LogOut className="ic" aria-hidden="true" />Sair deste aparelho</button>
            </>
          )}
          {vista === 'aparelhos' && (
            <>
              <button className="menu-voltar" onClick={() => setVista('menu')} autoFocus>
                <ArrowLeft className="ic" aria-hidden="true" />Aparelhos conectados
              </button>
              <ul className="aparelhos">
                {(aparelhos ?? []).map((a) => {
                  const tipo = TIPOS[a.tipo] ?? TIPOS.computador
                  return (
                    <li key={a.id}>
                      <tipo.Icone className="ic" aria-hidden="true" />
                      <div><strong>{a.este ? tipo.este : tipo.nome}</strong><span>{a.nome} · {quando(a.ultimo_uso)}</span></div>
                      {a.este ? <span className="selo">este</span> : (
                        <button className="link perigo" onClick={() => desconectar(a.id)} aria-label={`Desconectar ${tipo.nome}, ${a.nome}`}>Desconectar</button>
                      )}
                    </li>
                  )
                })}
              </ul>
              <button className="menu-perigo" onClick={sairDeTodos}><ShieldAlert className="ic" aria-hidden="true" />Sair de todos os aparelhos</button>
            </>
          )}
          {vista === 'senha' && <TrocarSenha onVoltar={() => setVista('menu')} onTrocou={senhaTrocada} />}
        </div>
      )}
    </div>
  )
}

function TrocarSenha({ onVoltar, onTrocou }) {
  const [atual, setAtual] = useState('')
  const [nova, setNova] = useState('')
  const [repetir, setRepetir] = useState('')
  const [erro, setErro] = useState(null) // { texto, campo }
  const [enviando, setEnviando] = useState(false)

  async function salvar(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      await acesso.trocarSenha(atual, nova, repetir)
      onTrocou()
    } catch (err) {
      setErro({ texto: err.message, campo: err.corpo?.campo })
      setEnviando(false)
    }
  }

  return (
    <form className="menu-senha" onSubmit={salvar}>
      <button type="button" className="menu-voltar" onClick={onVoltar}><ArrowLeft className="ic" aria-hidden="true" />Trocar senha</button>
      <CampoSenha id="senha-atual" rotulo="Senha atual" valor={atual} onMudar={setAtual} erro={erro?.campo === 'atual'} foco />
      <CampoSenha id="senha-nova" rotulo="Nova senha" valor={nova} onMudar={setNova} completar="new-password" erro={erro?.campo === 'nova'} />
      <CampoSenha id="senha-repetir" rotulo="Repita a nova senha" valor={repetir} onMudar={setRepetir} completar="new-password" />
      {erro && <Erro>{erro.texto}</Erro>}
      <p className="menu-aviso">Os outros aparelhos saem e precisam da senha nova.</p>
      <button className="btn" disabled={enviando}>Salvar a senha nova</button>
    </form>
  )
}
