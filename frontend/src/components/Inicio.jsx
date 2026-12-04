import { useEffect, useRef, useState } from 'react'
import { ArrowRight, Check, Sparkles } from 'lucide-react'
import { periodoDoDia, plural, SAUDACAO } from '../util'
import MaisPerguntas from './MaisPerguntas'
import { Cantos, Ilus, Pontos } from './Pecas'

const EXEMPLOS = ['Subnetting IPv4', 'Present perfect em inglês', 'JOINs em SQL', 'Permissões no Linux']

/** Tela inicial: saudação, campo para um assunto novo e o resumo da revisão de hoje. */
export default function Inicio({ estado, focar, onAprender, onMaterial, onEstudar, onMais, onErro }) {
  const [assunto, setAssunto] = useState('')
  const campo = useRef(null)
  const periodo = periodoDoDia()

  useEffect(() => { if (focar) campo.current?.focus() }, [focar])

  function enviar(e) {
    e.preventDefault()
    const texto = assunto.trim()
    if (!texto) return
    onAprender(texto)
  }

  // Quantas perguntas novas dá para pedir (o backend conta); 0 esconde o botão.
  const maisN = estado?.resumo?.pode_mais ?? 0

  const resumo = estado?.resumo
  const total = resumo?.total ?? 0
  const minutos = resumo?.minutos ?? 0
  const temTopicos = !!estado?.tem_topicos

  return (
    <>
      <section className="saudacao" aria-labelledby="titulo-saudacao">
        <h1 id="titulo-saudacao">
          <Ilus nome="lua-crescente" className="saud-lua" /><span>{SAUDACAO[periodo]}! O que você quer aprender de novo hoje?</span>
        </h1>
        <form className="novo-form" onSubmit={enviar}>
          <label className="sr-only" htmlFor="novo-topico">Assunto novo</label>
          <input
            id="novo-topico"
            ref={campo}
            value={assunto}
            onChange={(e) => setAssunto(e.target.value)}
            placeholder="Um assunto ou uma dúvida"
            autoComplete="off"
            maxLength={500}
          />
          <button className="btn" type="submit" disabled={!assunto.trim()}>
            <Sparkles className="ic" aria-hidden="true" />Aprender
          </button>
        </form>
        <p className="atalho-material">
          Tem uma apostila ou anotações? <button type="button" className="link" onClick={onMaterial}>Criar cards a partir delas</button>
        </p>
        {estado && !temTopicos && (
          <div className="sugestoes">
            Por exemplo:
            {EXEMPLOS.map((ex) => (
              <button key={ex} type="button" className="chip" onClick={() => onAprender(ex)}>{ex}</button>
            ))}
          </div>
        )}
      </section>

      <section className="secao">
        {!estado ? (
          <div className="carregando"><Pontos />Carregando…</div>
        ) : !temTopicos ? null : total > 0 ? (
          <div className="resumo com-janela">
            <Cantos quantos={1} />
            <div className="resumo-texto">
              <div className="resumo-cab">
                <h2>Sua revisão de hoje</h2>
                {resumo.revisados > 0 && (
                  <span className="feitos"><Check className="ic" aria-hidden="true" />{plural(resumo.revisados, 'revisado', 'revisados')} hoje</span>
                )}
              </div>
              <p>Leva uns {minutos} minutos. O que você errar volta daqui a pouco, na mesma revisão.</p>
              <div className="contagens">
                <div className="contagem" style={{ '--c': 'var(--lavanda)' }}><Ilus nome="vela" className="cont-ic" /><strong>{resumo.revisar}</strong><span>para revisar</span></div>
                <div className="contagem" style={{ '--c': 'var(--salvia)' }}><Ilus nome="broto" className="cont-ic" /><strong>{resumo.novos}</strong><span>{resumo.novos === 1 ? 'card novo' : 'cards novos'}</span></div>
                <div className="contagem" style={{ '--c': 'var(--roma)' }}><Ilus nome="cristal" className="cont-ic" /><strong>{resumo.perguntas_novas}</strong><span>{resumo.perguntas_novas === 1 ? 'pergunta nova' : 'perguntas novas'}</span></div>
              </div>
              <button className="btn grande" onClick={onEstudar}>
                {resumo.revisados > 0 ? 'Continuar a revisão' : 'Começar a revisão'}<ArrowRight className="ic" aria-hidden="true" />
              </button>
            </div>
            <Ilus nome="estante" className="janela" />
          </div>
        ) : (
          <div className="resumo em-dia">
            <Cantos quantos={1} />
            <Ilus nome="gato" className="gato" />
            <h2>Tudo em dia por hoje</h2>
            <p>
              {resumo.revisados > 0
                ? `Você revisou ${plural(resumo.revisados, 'card', 'cards')} hoje.`
                : 'Você já revisou o que vencia hoje.'}
              {estado.amanha.revisar + estado.amanha.chat > 0 &&
                ` Amanhã: ${estado.amanha.revisar} para revisar e ${plural(estado.amanha.chat, 'card novo', 'cards novos')}.`}
            </p>
            {maisN === 0 ? (
              <p className="aviso-mais"><Ilus nome="cristal-mini" className="mini" />Os tópicos que você praticou hoje ganham perguntas novas a partir de amanhã.</p>
            ) : (
              <div className="acoes" style={{ marginTop: 8 }}>
                <MaisPerguntas quantas={maisN} onMais={onMais} onErro={onErro} />
              </div>
            )}
          </div>
        )}
      </section>
    </>
  )
}
