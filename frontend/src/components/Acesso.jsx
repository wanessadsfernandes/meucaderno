import { useCallback, useEffect, useState } from 'react'
import { ArrowRight, Check, X } from 'lucide-react'
import { acesso, aoTerminarSessao, retomarSessao } from '../api'
import { CampoSenha, Erro } from './CamposLogin'
import MenuConta from './MenuConta'
import { Cantos, Ilus } from './Pecas'

/**
 * Porta de entrada do app. Com o login valendo, mostra "entrar" ou o primeiro acesso até haver
 * sessão; se a sessão acabar no meio do uso, o login aparece por cima, sem desmontar o app.
 * `children` recebe o menu da conta (null com o login desligado).
 */
export default function Acesso({ children }) {
  const [estado, setEstado] = useState(null)
  const [expirou, setExpirou] = useState(false)

  // Sem resposta do servidor, o app abre e mostra os próprios avisos de erro.
  const carregar = useCallback(() => {
    acesso.estado().then(setEstado).catch(() => setEstado({ login_ativo: false }))
  }, [])

  useEffect(carregar, [carregar])
  useEffect(() => aoTerminarSessao(() => setExpirou(true)), [])

  const continuar = (entrou) => { setExpirou(false); retomarSessao(entrou) }
  // Entrou pela tela cheia: um pedido que ficou esperando o login segue junto, sem a janela por cima.
  const entrouNaTela = (novo) => { setEstado(novo); continuar(true) }

  if (!estado) return null
  if (estado.login_ativo && !estado.logado) return <TelaLogin estado={estado} onEntrou={entrouNaTela} onRecarregar={carregar} />

  return (
    <>
      <div className="acesso-app" inert={expirou || undefined}>
        {children(estado.login_ativo ? <MenuConta onSaiu={carregar} /> : null)}
      </div>
      {expirou && <SessaoTerminou onEntrou={() => continuar(true)} onFechar={() => continuar(false)} />}
    </>
  )
}

/** Tela cheia: entrar, a pausa depois de muitos erros ou o primeiro acesso. */
function TelaLogin({ estado, onEntrou, onRecarregar }) {
  const [espera, setEspera] = useState(estado.espera ?? 0)
  const fimDaPausa = useCallback(() => { setEspera(0); onRecarregar() }, [onRecarregar])
  return (
    <main className="login-tela">
      <div className="login-coluna">
        <p className="marca-app login-marca"><Ilus nome="lua-marca" className="selo-app" />meu caderno</p>
        <section className="ficha login-carta" aria-labelledby="login-titulo">
          <Cantos />
          {espera > 0 ? <Bloqueado segundos={espera} onFim={fimDaPausa} />
            : estado.senha_criada ? <Entrar onEntrou={onEntrou} onPausa={setEspera} />
              : <PrimeiroAcesso regras={estado.regras_senha} onEntrou={onEntrou} onPausa={setEspera} onRecarregar={onRecarregar} />}
        </section>
      </div>
      <Ilus nome="jardim" className="login-jardim" />
    </main>
  )
}

function Entrar({ onEntrou, onPausa }) {
  const [ajuda, setAjuda] = useState(false)
  return (
    <>
      <h1 id="login-titulo" className="login-titulo">Que bom te ver de novo</h1>
      <p className="login-sub">Digite a sua senha para abrir o caderno.</p>
      <FormEntrar id="senha" botao="Entrar" onEntrou={onEntrou} onPausa={onPausa} />
      <p className="login-pe">
        Esqueceu a senha?{' '}
        <button type="button" className="link" aria-expanded={ajuda} aria-controls="como-trocar" onClick={() => setAjuda((a) => !a)}>
          Veja como trocar
        </button>
      </p>
      <div id="como-trocar" className="login-ajuda" hidden={!ajuda}>
        <p>Para criar uma senha nova, no servidor:</p>
        <ol>
          <li>Coloque <code>REDEFINIR_SENHA=1</code> nas variáveis de ambiente e reinicie o app. A senha antiga deixa de valer e todos os aparelhos saem.</li>
          <li>Copie do log o código novo, na linha “código de acesso”, e crie a senha aqui com ele.</li>
          <li>Tire <code>REDEFINIR_SENHA</code> do ambiente.</li>
        </ol>
      </div>
    </>
  )
}

/** Senha + "lembrar deste aparelho": a tela de entrar e o aviso de sessão terminada usam o mesmo. */
function FormEntrar({ id, botao, onEntrou, onPausa }) {
  const [senha, setSenha] = useState('')
  const [lembrar, setLembrar] = useState(true)
  const [erro, setErro] = useState(null)
  const [enviando, setEnviando] = useState(false)

  async function enviar(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      onEntrou(await acesso.entrar(senha, lembrar))
    } catch (err) {
      if (onPausa && err.corpo?.espera) onPausa(err.corpo.espera)
      else setErro(err.message)
      setEnviando(false)
    }
  }

  return (
    <form className="login-form" onSubmit={enviar}>
      <CampoSenha id={id} rotulo="Senha" valor={senha} onMudar={setSenha} erro={!!erro} descricao={erro ? `${id}-erro` : undefined} foco />
      {erro && <Erro id={`${id}-erro`}>{erro}</Erro>}
      <Lembrar marcado={lembrar} onMudar={setLembrar} />
      <button className="btn grande login-botao" disabled={enviando}>{botao}<ArrowRight className="ic" aria-hidden="true" /></button>
    </form>
  )
}

function Bloqueado({ segundos, onFim }) {
  const [resta, setResta] = useState(segundos)
  useEffect(() => {
    // Conta pelo relógio, não pelos ticks: em aba de fundo o navegador atrasa o setInterval.
    const fim = Date.now() + segundos * 1000
    const relogio = setInterval(() => {
      const s = Math.max(0, Math.ceil((fim - Date.now()) / 1000))
      setResta(s)
      if (s === 0) onFim()
    }, 1000)
    return () => clearInterval(relogio)
  }, [segundos, onFim])

  const minutos = Math.ceil(resta / 60)
  return (
    <div className="login-bloqueio">
      <Ilus nome="lua-nova" className="login-lua" />
      <h1 id="login-titulo" className="login-titulo">Uma pausa de segurança</h1>
      <p className="login-sub">Foram várias tentativas erradas seguidas. O login volta a funcionar em</p>
      <p className="login-relogio" aria-hidden="true">
        {String(Math.floor(resta / 60)).padStart(2, '0')}:{String(resta % 60).padStart(2, '0')}
      </p>
      {/* para leitor de tela, uma vez por minuto (a cada segundo seria barulho demais) */}
      <p className="sr-only" aria-live="polite">{minutos > 1 ? `${minutos} minutos.` : 'Menos de um minuto.'}</p>
      <form className="login-form" onSubmit={(e) => e.preventDefault()}>
        <CampoSenha id="senha" rotulo="Senha" valor="" onMudar={() => {}} desligado />
        <button className="btn grande login-botao" disabled>Entrar</button>
      </form>
      <p className="login-pe">Se não foi você tentando, ninguém entrou: o caderno continua protegido.</p>
    </div>
  )
}

function PrimeiroAcesso({ regras, onEntrou, onPausa, onRecarregar }) {
  const [codigo, setCodigo] = useState('')
  const [senha, setSenha] = useState('')
  const [repetir, setRepetir] = useState('')
  const [lembrar, setLembrar] = useState(true)
  const [erro, setErro] = useState(null) // { texto, campo }
  const [enviando, setEnviando] = useState(false)

  async function enviar(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      onEntrou(await acesso.criar(codigo, senha, repetir, lembrar))
    } catch (err) {
      if (err.corpo?.espera) onPausa(err.corpo.espera)
      else if (err.status === 409) onRecarregar() // a senha já foi criada em outro aparelho: vai para "entrar"
      else setErro({ texto: err.message, campo: err.corpo?.campo })
      setEnviando(false)
    }
  }

  const codigoErrado = erro?.campo === 'codigo'
  return (
    <>
      <h1 id="login-titulo" className="login-titulo">Proteja o seu caderno</h1>
      <p className="login-sub">É o primeiro acesso online. Crie a senha que vai abrir o caderno em qualquer aparelho.</p>
      <form className="login-form" onSubmit={enviar}>
        <div className="login-campo">
          <label htmlFor="codigo">Código de acesso</label>
          <input
            id="codigo"
            className={`codigo${codigoErrado ? ' com-erro' : ''}`}
            value={codigo}
            onChange={(e) => setCodigo(e.target.value)}
            placeholder="LUA-4821-ROSA"
            autoComplete="off"
            autoCapitalize="characters"
            spellCheck={false}
            autoFocus
            required
            aria-invalid={codigoErrado || undefined}
            aria-describedby="codigo-dica"
          />
          <small id="codigo-dica">Está no log do servidor, na linha “código de acesso”. Vale só até a senha ser criada.</small>
        </div>
        <CampoSenha id="nova" rotulo="Nova senha" valor={senha} onMudar={setSenha} completar="new-password" erro={erro?.campo === 'senha'} />
        <CampoSenha id="repetir" rotulo="Repita a senha" valor={repetir} onMudar={setRepetir} completar="new-password" />
        <Requisitos senha={senha} repetir={repetir} regras={regras} />
        {erro && <Erro>{erro.texto}</Erro>}
        <Lembrar marcado={lembrar} onMudar={setLembrar} />
        <button className="btn grande login-botao" disabled={enviando}>Proteger meu caderno<ArrowRight className="ic" aria-hidden="true" /></button>
      </form>
    </>
  )
}

/** As regras da senha (vindas do backend) conferidas enquanto digita; o backend confere de novo. */
function Requisitos({ senha, repetir, regras }) {
  const longa = [...senha].length >= regras.minimo
  const lista = [
    [longa, `Pelo menos ${regras.minimo} caracteres`],
    [senha.length > 0 && senha === repetir, 'As duas senhas iguais'],
    [longa && !regras.comuns.includes(senha.toLowerCase()), 'Não é uma senha muito comum'],
  ]
  return (
    <ul className="login-regras" aria-label="Regras da senha">
      {lista.map(([cumprida, texto]) => (
        <li key={texto} className={cumprida ? 'ok' : ''}>
          {cumprida ? <Check className="ic" aria-hidden="true" /> : <span className="bolinha" aria-hidden="true" />}{texto}
          <span className="sr-only">{cumprida ? ': cumprida' : ': ainda não'}</span>
        </li>
      ))}
    </ul>
  )
}

function Lembrar({ marcado, onMudar }) {
  return (
    <label className="login-lembrar">
      <input type="checkbox" checked={marcado} onChange={(e) => onMudar(e.target.checked)} />Lembrar deste aparelho por 30 dias
    </label>
  )
}

/** A sessão acabou no meio do uso: o login aparece por cima e, depois de entrar, tudo continua. */
function SessaoTerminou({ onEntrou, onFechar }) {
  // Ao fechar, o foco volta para onde estava no app.
  useEffect(() => {
    const antes = document.activeElement
    return () => antes?.focus?.()
  }, [])
  useEffect(() => {
    const fechar = (e) => { if (e.key === 'Escape') onFechar() }
    window.addEventListener('keydown', fechar)
    return () => window.removeEventListener('keydown', fechar)
  }, [onFechar])

  return (
    <div className="modal-fundo">
      <section className="ficha modal-login" role="dialog" aria-modal="true" aria-labelledby="expirou-titulo" aria-describedby="expirou-texto">
        <Cantos quantos={2} />
        <button className="modal-fechar" onClick={onFechar} aria-label="Fechar"><X className="ic" aria-hidden="true" /></button>
        <Ilus nome="lua-quarto" className="login-lua" />
        <h2 id="expirou-titulo" className="login-titulo">Sua sessão terminou</h2>
        <p id="expirou-texto" className="login-sub">Por segurança, entre de novo. O que você já respondeu está salvo e tudo continua de onde parou.</p>
        <FormEntrar id="senha-modal" botao="Continuar" onEntrou={onEntrou} />
      </section>
    </div>
  )
}
