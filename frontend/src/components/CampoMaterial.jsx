import { useState } from 'react'
import { FileText, Upload, X } from 'lucide-react'
import { ACEITOS, problemaNoArquivo, tamanhoArquivo } from '../arquivo'
import { Seg } from './Pecas'

/** "Seu material": colar um texto ou enviar um arquivo (conferido antes de aceitar). */
export default function CampoMaterial({ fonte, onFonte, texto, onTexto, arquivo, onArquivo, onErro, placeholder, dicaArquivo }) {
  const [sobre, setSobre] = useState(false) // arrastando um arquivo por cima

  function escolher(f) {
    if (!f) return
    const problema = problemaNoArquivo(f)
    if (problema) onErro(problema)
    else onArquivo(f)
  }

  return (
    <section className="campo">
      <div className="campo-cab">
        <h3>Seu material</h3>
        <Seg rotulo="Como enviar o material" opcoes={[['texto', 'Colar texto'], ['arquivo', 'Enviar arquivo']]} valor={fonte} onMudar={onFonte} />
      </div>
      {fonte === 'texto' ? (
        <textarea
          className="material-texto"
          aria-label="Texto do material"
          value={texto}
          onChange={(e) => onTexto(e.target.value)}
          placeholder={placeholder}
          maxLength={150000}
          autoFocus
        />
      ) : !arquivo ? (
        <label
          className={`soltar${sobre ? ' sobre' : ''}`}
          onDragOver={(e) => { e.preventDefault(); setSobre(true) }}
          onDragLeave={() => setSobre(false)}
          onDrop={(e) => { e.preventDefault(); setSobre(false); escolher(e.dataTransfer.files[0]) }}
        >
          <input type="file" className="sr" accept={ACEITOS} onChange={(e) => escolher(e.target.files[0])} />
          <Upload className="ic" aria-hidden="true" />
          <strong>Solte o arquivo aqui ou clique para escolher</strong>
          <span>{dicaArquivo}</span>
        </label>
      ) : (
        <div className="arquivo-escolhido">
          <FileText className="ic" aria-hidden="true" />
          <span>{arquivo.name} <small>{tamanhoArquivo(arquivo.size)}</small></span>
          <button type="button" onClick={() => onArquivo(null)} aria-label="Tirar o arquivo"><X className="ic" /></button>
        </div>
      )}
    </section>
  )
}
