import { useEffect, useMemo, useRef, useState } from 'react'
import { Check, FileText, Pencil, Plus, Sparkles, Upload, X } from 'lucide-react'
import { api, semInternet } from '../api'
import { corDaArea, NOME_NIVEL } from '../util'
import { Cantos, IconeArea, Ilus, Nivel, Pontos } from './Pecas'

const TIPOS = { flash: 'Virar o card', multipla: 'Múltipla escolha', aberta: 'Resposta escrita' }
const QUANTIDADES = [5, 10, 20, 30]
const NOVA_AREA = '__nova__'
const ACEITOS = '.pdf,.txt,.md,.markdown,image/png,image/jpeg,image/gif,image/webp'
const MAX_PDF = 20 * 1024 * 1024
const MAX_IMAGEM = 5 * 1024 * 1024

const textoNivel = (n) => (n === 'auto'
  ? 'A IA começa pelo básico e sobe conforme o material permite.'
  : `Nível ${n}: ${NOME_NIVEL[n]}.`)

function tamanhoArquivo(bytes) {
  return bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

/** Confere o arquivo antes de enviar; devolve a mensagem de erro ou null. */
function problemaNoArquivo(arquivo) {
  const nome = arquivo.name.toLowerCase()
  const pdf = arquivo.type === 'application/pdf' || nome.endsWith('.pdf')
  const imagem = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'].includes(arquivo.type)
  const texto = /\.(txt|md|markdown)$/.test(nome)
  if (!pdf && !imagem && !texto) return 'Formato não aceito. Envie PDF, TXT, Markdown ou uma imagem PNG, JPG, GIF ou WebP.'
  if (pdf && arquivo.size > MAX_PDF) return 'O PDF passa de 20 MB. Envie só as páginas que quer estudar.'
  if (imagem && arquivo.size > MAX_IMAGEM) return 'A imagem passa de 5 MB. Tire a foto com menos resolução ou recorte a página.'
  return null
}

/** Grupo de botões em que só um fica marcado (quantidade, nível, quando...). */
function Seg({ rotulo, opcoes, valor, onMudar }) {
  return (
    <div className="seg" role="group" aria-label={rotulo}>
      {opcoes.map(([v, texto]) => (
        <button key={v} type="button" aria-pressed={v === valor} onClick={() => onMudar(v)}>{texto}</button>
      ))}
    </div>
  )
}

/** Só os campos de um card novo (o que a API de salvar espera). */
const cardNovo = ({ tipo, pergunta, contexto, resposta, opcoes, correta, explicacao, nivel }) =>
  ({ tipo, pergunta, contexto, resposta, opcoes, correta, explicacao, nivel })

/** Cards da API para a lista: marcados, com o texto salvo (para saber se a edição mudou). */
const paraLista = (cards) => cards.map((c) => ({ ...c, marcado: true, salvo: { pergunta: c.pergunta, resposta: c.resposta } }))

/** Criar cards de um material (texto ou arquivo). Os cards gerados já entram na revisão:
 *  desmarcar apaga, marcar grava de novo e "Pronto" salva a edição. */
export default function Material({ estado, onConcluir, onMudou, onErro }) {
  const areas = useMemo(() => estado?.areas ?? [], [estado])
  const topicos = estado?.topicos ?? []

  // formulário
  const [fonte, setFonte] = useState('texto')
  const [texto, setTexto] = useState('')
  const [arquivo, setArquivo] = useState(null)
  const [sobre, setSobre] = useState(false) // arrastando um arquivo por cima
  const [area, setArea] = useState('') // '' = a IA escolhe
  const [areaNova, setAreaNova] = useState('')
  const [topico, setTopico] = useState('')
  const [quantidade, setQuantidade] = useState(10)
  const [nivel, setNivel] = useState('auto')
  const [tipos, setTipos] = useState(new Set(Object.keys(TIPOS)))
  const [foco, setFoco] = useState('')
  const [quando, setQuando] = useState('hoje')

  // resultado
  const [fase, setFase] = useState('opcoes') // opcoes | cards
  const [gerando, setGerando] = useState(false)
  const [ocupado, setOcupado] = useState(null) // índice do card que está sendo tirado ou devolvido
  const [gerado, setGerado] = useState(null) // { area, icone, topico, quando, cards: [{ ...card, marcado, salvo }] }
  const [editando, setEditando] = useState(null)
  const topo = useRef(null)

  // trocar de fase volta ao topo do painel do meio
  useEffect(() => {
    topo.current?.closest('.painel-rolagem')?.scrollTo({ top: 0 })
  }, [fase])

  const nomeArea = area === NOVA_AREA ? areaNova.trim() : area
  const topicosDaArea = topicos.filter((t) => !nomeArea || areas.find((a) => a.id === t.area_id)?.nome === nomeArea)
  // o tamanho mínimo do texto o backend confere (e explica, se faltar)
  const temMaterial = fonte === 'texto' ? !!texto.trim() : !!arquivo
  const podeGerar = temMaterial && tipos.size > 0 && !(area === NOVA_AREA && !nomeArea) && !gerando

  function escolherArquivo(f) {
    if (!f) return
    const problema = problemaNoArquivo(f)
    if (problema) {
      onErro(problema)
      return
    }
    setArquivo(f)
  }

  function alternarTipo(t) {
    setTipos((atual) => {
      const n = new Set(atual)
      if (n.has(t)) n.delete(t)
      else n.add(t)
      return n
    })
  }

  /** Gera e grava os cards. Com mais = true, gera outros no mesmo tópico e junta à lista. */
  async function gerar(mais = false) {
    if (semInternet()) {
      onErro('Criar cards precisa de internet: a IA lê o material. A revisão dos cards que você já tem funciona sem ela.')
      return
    }
    const f = new FormData()
    if (fonte === 'texto') f.append('texto', texto.trim())
    else f.append('arquivo', arquivo)
    f.append('area', mais ? gerado.area : nomeArea)
    f.append('topico', mais ? gerado.topico : topico.trim())
    f.append('quantidade', String(quantidade))
    f.append('nivel', nivel)
    f.append('tipos', Object.keys(TIPOS).filter((t) => tipos.has(t)).join(','))
    f.append('foco', foco.trim())
    f.append('quando', mais ? gerado.quando : quando)
    if (mais) f.append('evitar', JSON.stringify(gerado.cards.map((c) => c.pergunta)))

    setGerando(true)
    setEditando(null)
    try {
      const res = await api.gerarMaterial(f)
      if (mais) setGerado((g) => ({ ...g, cards: [...g.cards, ...paraLista(res.cards)] }))
      else setGerado({ ...res, cards: paraLista(res.cards) })
      setFase('cards')
      onMudou()
    } catch (e) {
      onErro(e.message)
    } finally {
      setGerando(false)
    }
  }

  const mudarCard = (i, mudanca) =>
    setGerado((g) => ({ ...g, cards: g.cards.map((c, j) => (j === i ? { ...c, ...mudanca } : c)) }))

  /** Desmarcar tira o card da revisão (apaga); marcar de novo grava outra vez. */
  async function alternarCard(i) {
    const c = gerado.cards[i]
    setOcupado(i)
    try {
      if (c.marcado) {
        await api.excluirCards([c.id])
        mudarCard(i, { marcado: false })
      } else {
        const { cards } = await api.salvarMaterial({
          area: gerado.area, icone: gerado.icone, topico: gerado.topico, quando: gerado.quando, cards: [cardNovo(c)],
        })
        mudarCard(i, { ...cards[0], marcado: true, salvo: { pergunta: cards[0].pergunta, resposta: cards[0].resposta } })
      }
      onMudou()
    } catch (e) {
      onErro(e.message)
    } finally {
      setOcupado(null)
    }
  }

  /** "Pronto": grava a edição se o card está na revisão e o texto mudou. */
  async function terminarEdicao(i) {
    const c = gerado.cards[i]
    setEditando(null)
    const mudou = c.pergunta.trim() !== c.salvo.pergunta || c.resposta.trim() !== c.salvo.resposta
    if (!c.marcado || !mudou) return
    if (!c.pergunta.trim() || !c.resposta.trim()) {
      mudarCard(i, { pergunta: c.salvo.pergunta, resposta: c.salvo.resposta })
      onErro('A pergunta e a resposta não podem ficar vazias. Voltei o texto de antes.')
      return
    }
    try {
      const card = await api.editarCard(c.id, c.pergunta, c.resposta)
      mudarCard(i, { pergunta: card.pergunta, resposta: card.resposta, salvo: { pergunta: card.pergunta, resposta: card.resposta } })
    } catch (e) {
      onErro(e.message)
    }
  }

  // Fase 2: cards gerados
  if (fase === 'cards' && gerado) {
    const areaExistente = areas.find((a) => a.nome.toLowerCase() === gerado.area.toLowerCase())
    const cor = areaExistente ? corDaArea(areaExistente.slot) : 'var(--lavanda)'
    const marcados = gerado.cards.filter((c) => c.marcado).length
    const naRevisao = gerado.quando === 'hoje' ? 'na revisão de hoje' : 'na revisão de amanhã'
    return (
      <div className="material-layout" ref={topo}>
        <article className="ficha material" style={{ '--cor': cor }}>
          <div className="ficha-cab">
            <div className="ficha-assunto">
              <span className="icone-area"><IconeArea nome={gerado.icone} /></span>
              <div><small>{gerado.area}, {gerado.topico}</small><strong>{marcados} {marcados === 1 ? 'card' : 'cards'} {naRevisao}</strong></div>
            </div>
            <span className="selo"><Sparkles className="ic" aria-hidden="true" /> Criados pela IA</span>
          </div>
          <p className="campo-dica topo">Já estão na sua revisão. Desmarque o que não quiser e edite o que precisar.</p>

          <ul className="gerados">
            {gerado.cards.map((c, i) => (
              <li key={i}>
                <input
                  type="checkbox"
                  id={`gerado-${i}`}
                  checked={c.marcado}
                  disabled={ocupado === i}
                  onChange={() => alternarCard(i)}
                  aria-label="Manter este card na revisão"
                />
                <div className="gerado-corpo">
                  <div className="gerado-meta"><span className="tipo">{TIPOS[c.tipo]}</span><Nivel n={c.nivel} /></div>
                  {editando === i ? (
                    <div className="gerado-editar">
                      <textarea
                        aria-label="Pergunta"
                        rows={2}
                        value={c.pergunta}
                        onChange={(e) => mudarCard(i, { pergunta: e.target.value })}
                        autoFocus
                      />
                      <textarea
                        aria-label="Resposta"
                        rows={2}
                        value={c.resposta}
                        onChange={(e) => mudarCard(i, { resposta: e.target.value })}
                      />
                    </div>
                  ) : (
                    <>
                      <label htmlFor={`gerado-${i}`} className="gerado-p">{c.pergunta}</label>
                      <p className="gerado-r">{c.resposta}</p>
                    </>
                  )}
                </div>
                <button
                  type="button"
                  className="btn-mini"
                  onClick={() => (editando === i ? terminarEdicao(i) : setEditando(i))}
                >
                  {editando === i ? <><Check className="ic" aria-hidden="true" />Pronto</> : <><Pencil className="ic" aria-hidden="true" />Editar</>}
                </button>
              </li>
            ))}
          </ul>
          {gerando && <div className="carregando"><Pontos />A IA está criando mais cards…</div>}
        </article>

        <aside className="caixa-gerar" aria-label="Cards do material">
          <div className="caixa-info">
            <strong className="caixa-total">{marcados} {naRevisao}</strong>
            <ul className="caixa-resumo">
              <li>{gerado.area}, {gerado.topico}</li>
            </ul>
          </div>
          <div className="caixa-acoes">
            <button className="link" onClick={() => setFase('opcoes')} disabled={gerando}>Mudar as opções</button>
            <button className="btn sec" onClick={() => gerar(true)} disabled={gerando}>
              {gerando ? <><Pontos />Gerando…</> : <><Plus className="ic" aria-hidden="true" />Gerar mais {quantidade}</>}
            </button>
            <button className="btn" onClick={onConcluir} disabled={gerando}>
              <Check className="ic" aria-hidden="true" />Concluir
            </button>
          </div>
        </aside>
      </div>
    )
  }

  // Fase 1: formulário
  return (
    <div className="material-layout" ref={topo}>
      <article className="ficha material form" style={{ '--cor': 'var(--salvia)' }}>
        <Cantos quantos={2} />
        <h1 className="titulo-pag"><Ilus nome="bola" className="titulo-ilus" />Criar cards de um material</h1>

        <section className="campo">
          <div className="campo-cab">
            <h3>Seu material</h3>
            <Seg rotulo="Como enviar o material" opcoes={[['texto', 'Colar texto'], ['arquivo', 'Enviar arquivo']]} valor={fonte} onMudar={setFonte} />
          </div>
          {fonte === 'texto' ? (
            <textarea
              className="material-texto"
              aria-label="Texto do material"
              value={texto}
              onChange={(e) => setTexto(e.target.value)}
              placeholder="Cole aqui o trecho da apostila, da documentação ou as suas anotações. A IA cria os cards só com o que estiver aqui."
              maxLength={150000}
              autoFocus
            />
          ) : !arquivo ? (
            <label
              className={`soltar${sobre ? ' sobre' : ''}`}
              onDragOver={(e) => { e.preventDefault(); setSobre(true) }}
              onDragLeave={() => setSobre(false)}
              onDrop={(e) => { e.preventDefault(); setSobre(false); escolherArquivo(e.dataTransfer.files[0]) }}
            >
              <input type="file" className="sr" accept={ACEITOS} onChange={(e) => escolherArquivo(e.target.files[0])} />
              <Upload className="ic" aria-hidden="true" />
              <strong>Solte o arquivo aqui ou clique para escolher</strong>
              <span>PDF (até 20 MB), TXT, Markdown ou foto de uma página</span>
            </label>
          ) : (
            <div className="arquivo-escolhido">
              <FileText className="ic" aria-hidden="true" />
              <span>{arquivo.name} <small>{tamanhoArquivo(arquivo.size)}</small></span>
              <button type="button" onClick={() => setArquivo(null)} aria-label="Tirar o arquivo"><X className="ic" /></button>
            </div>
          )}
        </section>

        <div className="mat-opcoes">
          <div className="mat-opcao">
            <span className="mat-rotulo">Onde guardar</span>
            <div>
              <div className="grade-campos">
                <label>Área
                  <select value={area} onChange={(e) => setArea(e.target.value)}>
                    <option value="">A IA escolhe</option>
                    {areas.map((a) => <option key={a.id} value={a.nome}>{a.nome}</option>)}
                    <option value={NOVA_AREA}>Nova área…</option>
                  </select>
                </label>
                {area === NOVA_AREA && (
                  <label>Nome da área nova
                    <input value={areaNova} onChange={(e) => setAreaNova(e.target.value)} maxLength={60} placeholder="Ex.: Docker" autoFocus />
                  </label>
                )}
                <label>Tópico
                  <input
                    list="topicos-material"
                    value={topico}
                    onChange={(e) => setTopico(e.target.value)}
                    maxLength={100}
                    placeholder="A IA sugere"
                  />
                  <datalist id="topicos-material">{topicosDaArea.map((t) => <option key={t.id} value={t.nome} />)}</datalist>
                </label>
              </div>
              <p className="campo-dica">Escolha um tópico que você já estuda para juntar os cards novos aos dele.</p>
            </div>
          </div>

          <div className="mat-opcao">
            <span className="mat-rotulo">Quantos cards</span>
            <Seg rotulo="Quantos cards" opcoes={QUANTIDADES.map((q) => [q, String(q)])} valor={quantidade} onMudar={setQuantidade} />
          </div>

          <div className="mat-opcao">
            <span className="mat-rotulo">Nível</span>
            <div>
              <Seg
                rotulo="Nível"
                opcoes={[['auto', 'Automático'], ...[1, 2, 3, 4, 5].map((n) => [n, String(n)])]}
                valor={nivel}
                onMudar={setNivel}
              />
              <p className="campo-dica">{textoNivel(nivel)}</p>
            </div>
          </div>

          <div className="mat-opcao">
            <span className="mat-rotulo">Tipos de card</span>
            <div className="marcar">
              {Object.entries(TIPOS).map(([k, t]) => (
                <label key={k}><input type="checkbox" checked={tipos.has(k)} onChange={() => alternarTipo(k)} />{t}</label>
              ))}
            </div>
          </div>

          <div className="mat-opcao">
            <span className="mat-rotulo">Entram na revisão</span>
            <Seg rotulo="Quando entram na revisão" opcoes={[['hoje', 'Hoje'], ['amanha', 'Amanhã']]} valor={quando} onMudar={setQuando} />
          </div>

          <div className="mat-opcao">
            <label className="mat-rotulo" htmlFor="foco-material">Foco <span className="opcional">(opcional)</span></label>
            <input
              id="foco-material"
              className="campo-linha"
              value={foco}
              onChange={(e) => setFoco(e.target.value)}
              maxLength={300}
              placeholder="Ex.: só os comandos; cai na prova de quinta"
            />
          </div>
        </div>
      </article>

      <aside className="caixa-gerar" aria-label="Gerar os cards">
        <p className="caixa-nota">
          {!temMaterial ? (fonte === 'texto' ? 'Cole o material para gerar os cards.' : 'Escolha um arquivo para gerar os cards.')
            : !tipos.size ? 'Escolha ao menos um tipo de card.'
              : `Entram na revisão de ${quando === 'hoje' ? 'hoje' : 'amanhã'}. Leva uns 30 segundos.`}
        </p>
        <button className="btn" onClick={() => gerar()} disabled={!podeGerar}>
          {gerando ? <><Pontos />Lendo o material…</> : <><Sparkles className="ic" aria-hidden="true" />Gerar {quantidade} cards</>}
        </button>
      </aside>
    </div>
  )
}
