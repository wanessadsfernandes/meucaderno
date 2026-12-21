import { useState } from 'react'
import { Check, FileText, Sparkles } from 'lucide-react'
import { api } from '../api'
import { nomeDoDia, plural } from '../util'
import { Cantos, Pontos, Seg } from './Pecas'
import CampoMaterial from './CampoMaterial'

const MODOS = [
  { id: 'extrair', titulo: 'Extrair as perguntas que já estão nele', dica: 'Para listas de perguntas de entrevista: a IA separa cada uma e escreve a resposta esperada.' },
  { id: 'criar', titulo: 'Criar perguntas a partir do conteúdo', dica: 'Para apostilas e artigos: a IA cria perguntas no estilo de entrevista sobre o que está no texto.' },
]
const NOME_MODO = { extrair: 'Perguntas extraídas', criar: 'Criadas do conteúdo' }

/** Materiais da preparação: o que já foi anexado (só o registro) e o formulário para anexar mais. */
export default function PreparacaoMateriais({ painel, onMudou, onErro }) {
  const [fonte, setFonte] = useState('texto')
  const [texto, setTexto] = useState('')
  const [arquivo, setArquivo] = useState(null)
  const [modo, setModo] = useState('extrair')
  const [topicoId, setTopicoId] = useState('0')
  const [quantidade, setQuantidade] = useState(0)
  const [foco, setFoco] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [pronto, setPronto] = useState(null) // { perguntas, assuntos_novos } do último envio

  const temMaterial = fonte === 'texto' ? texto.trim().length >= 20 : !!arquivo

  async function enviar() {
    const f = new FormData()
    if (fonte === 'texto') f.append('texto', texto.trim())
    else f.append('arquivo', arquivo)
    f.append('modo', modo)
    f.append('quantidade', String(quantidade))
    f.append('topico_id', topicoId)
    f.append('foco', foco.trim())
    setEnviando(true)
    setPronto(null)
    try {
      setPronto(await api.anexarMaterial(f))
      setTexto('')
      setArquivo(null)
      onMudou()
    } catch (e) {
      onErro(e.message)
    } finally {
      setEnviando(false)
    }
  }

  return (
    <>
      {painel.materiais.length > 0 && (
        <section className="bloco">
          <div className="bloco-cab">
            <div><h2>Já anexados</h2><p className="sub">O arquivo não fica guardado: só o nome e as perguntas que saíram dele.</p></div>
          </div>
          <ul className="prep-materiais">
            {painel.materiais.map((m) => (
              <li key={m.id}>
                <FileText className="ic" aria-hidden="true" />
                <span className="prep-mat-nome">{m.nome}<small>{m.tipo} · {nomeDoDia(new Date(m.criado_em))} · {NOME_MODO[m.modo]}</small></span>
                <span className="selo">{plural(m.perguntas, 'pergunta', 'perguntas')}</span>
              </li>
            ))}
          </ul>
        </section>
      )}

      {pronto && (
        <p className="prep-pronto" role="status">
          <Check className="ic" aria-hidden="true" />
          {plural(pronto.perguntas, 'pergunta entrou', 'perguntas entraram')} na preparação
          {pronto.assuntos_novos > 0 && `, com ${plural(pronto.assuntos_novos, 'assunto novo', 'assuntos novos')}`}.
        </p>
      )}

      <div className="material-layout">
        <article className="ficha material form" style={{ '--cor': 'var(--salvia)' }}>
          <Cantos quantos={2} />
          <h2 className="prep-h2">{painel.materiais.length ? 'Anexar mais um material' : 'Anexar um material'}</h2>
          <CampoMaterial
            fonte={fonte}
            onFonte={setFonte}
            texto={texto}
            onTexto={setTexto}
            arquivo={arquivo}
            onArquivo={setArquivo}
            onErro={onErro}
            placeholder="Cole aqui uma lista de perguntas de entrevista, um trecho de documentação ou as suas anotações."
            dicaArquivo="Lista de perguntas, apostila, artigo, anotações. PDF (até 20 MB), TXT, Markdown ou foto"
          />

          <div className="mat-opcoes">
            <div className="mat-opcao">
              <span className="mat-rotulo">O que fazer</span>
              <div className="prep-modos">
                {MODOS.map((m) => (
                  <label key={m.id} className="prep-modo">
                    <input type="radio" name="modo" checked={modo === m.id} onChange={() => setModo(m.id)} />
                    <span><strong>{m.titulo}</strong><small>{m.dica}</small></span>
                  </label>
                ))}
              </div>
            </div>
            <div className="mat-opcao">
              <label className="mat-rotulo" htmlFor="assunto-material">Assunto</label>
              <div>
                <select id="assunto-material" className="campo-linha" value={topicoId} onChange={(e) => setTopicoId(e.target.value)}>
                  <option value="0">A IA distribui entre os assuntos da preparação</option>
                  {painel.assuntos.map((a) => <option key={a.id} value={a.id}>{a.nome}</option>)}
                </select>
                {topicoId === '0' && <p className="campo-dica">Perguntas que não encaixam em nenhum viram um assunto novo da preparação.</p>}
              </div>
            </div>
            <div className="mat-opcao">
              <span className="mat-rotulo">Quantas no máximo</span>
              <Seg rotulo="Quantas perguntas" opcoes={[[10, '10'], [20, '20'], [30, '30'], [0, 'Todas']]} valor={quantidade} onMudar={setQuantidade} />
            </div>
            <div className="mat-opcao">
              <label className="mat-rotulo" htmlFor="foco-entrevista">Foco <span className="opcional">(opcional)</span></label>
              <input id="foco-entrevista" className="campo-linha" value={foco} onChange={(e) => setFoco(e.target.value)} maxLength={300}
                placeholder="Ex.: só as perguntas técnicas; ignore as comportamentais" />
            </div>
          </div>
        </article>
        <aside className="caixa-gerar" aria-label="Anexar o material">
          <p className="caixa-nota">
            {temMaterial ? 'As perguntas entram direto na preparação. Leva uns 30 segundos.'
              : fonte === 'texto' ? 'Cole o material (pelo menos 20 caracteres).' : 'Escolha um arquivo.'}
          </p>
          <button className="btn" onClick={enviar} disabled={!temMaterial || enviando}>
            {enviando ? <><Pontos />Lendo o material…</> : <><Sparkles className="ic" aria-hidden="true" />{modo === 'extrair' ? 'Extrair as perguntas' : 'Criar as perguntas'}</>}
          </button>
        </aside>
      </div>
    </>
  )
}
