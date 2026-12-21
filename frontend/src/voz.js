// Voz no simulado, com o que o próprio navegador oferece: ditado (fala vira texto) e leitura
// em voz alta. O ditado funciona no Chrome e no Edge; em outros navegadores, a resposta é digitada.
import { useCallback, useEffect, useRef, useState } from 'react'

const Reconhecimento = typeof window === 'undefined' ? null : window.SpeechRecognition || window.webkitSpeechRecognition
export const temDitado = !!Reconhecimento
export const temLeitura = typeof window !== 'undefined' && 'speechSynthesis' in window

const FEMININAS = /francisca|maria|luciana|thalita|vit[oó]ria|camila|female|feminina/i

// Uma voz em português do Brasil, feminina quando houver (é a entrevistadora).
function vozDaEntrevistadora() {
  const vozes = window.speechSynthesis.getVoices().filter((v) => v.lang.replace('_', '-').toLowerCase().startsWith('pt'))
  const br = vozes.filter((v) => v.lang.toLowerCase().includes('br'))
  return br.find((v) => FEMININAS.test(v.name)) ?? br[0] ?? vozes[0] ?? null
}

/** Lê o texto em voz alta (para o que estava sendo lido). aoTerminar é chamado no fim. */
export function falar(texto, aoTerminar) {
  if (!temLeitura) return
  window.speechSynthesis.cancel()
  const fala = new SpeechSynthesisUtterance(texto)
  fala.lang = 'pt-BR'
  fala.voice = vozDaEntrevistadora()
  fala.onend = aoTerminar
  window.speechSynthesis.speak(fala)
}

export function calar() {
  if (temLeitura) window.speechSynthesis.cancel()
}

const ERROS = {
  'not-allowed': 'O navegador não deixou usar o microfone. Libere o microfone para este site e tente de novo.',
  'service-not-allowed': 'O navegador não deixou usar o microfone. Libere o microfone para este site e tente de novo.',
  'audio-capture': 'Nenhum microfone encontrado.',
  network: 'Sem conexão para reconhecer a voz. Confira a internet ou digite a resposta.',
}

/** Ditado contínuo: `final` é o que o navegador já confirmou e `parcial` o trecho ainda em
 *  ajuste. O navegador para sozinho depois de um silêncio; enquanto `ouvindo`, ele recomeça. */
export function useDitado() {
  const [ouvindo, setOuvindo] = useState(false)
  const [final, setFinal] = useState('')
  const [parcial, setParcial] = useState('')
  const [erro, setErro] = useState(null)
  const rec = useRef(null)
  const querOuvir = useRef(false)

  const parar = useCallback(() => {
    querOuvir.current = false
    rec.current?.stop()
    setOuvindo(false)
  }, [])

  const comecar = useCallback((textoInicial = '') => {
    if (!Reconhecimento) return
    setErro(null)
    setFinal(textoInicial)
    setParcial('')
    rec.current?.abort()
    const r = new Reconhecimento()
    // Um reconhecedor antigo ainda pode disparar eventos depois de parado: só o atual conta.
    const atual = () => rec.current === r
    r.lang = 'pt-BR'
    r.continuous = true
    r.interimResults = true
    r.onresult = (e) => {
      if (!atual()) return
      let confirmado = ''
      let ajuste = ''
      for (let i = e.resultIndex; i < e.results.length; i++) {
        if (e.results[i].isFinal) confirmado += e.results[i][0].transcript
        else ajuste += e.results[i][0].transcript
      }
      if (confirmado) setFinal((f) => `${f}${f && !f.endsWith(' ') ? ' ' : ''}${confirmado.trim()}`)
      setParcial(ajuste)
    }
    r.onerror = (e) => {
      if (atual() && ERROS[e.error]) {
        setErro(ERROS[e.error])
        querOuvir.current = false
        setOuvindo(false)
      }
    }
    r.onend = () => {
      if (!atual()) return
      setParcial('')
      if (querOuvir.current) r.start()
    }
    rec.current = r
    querOuvir.current = true
    r.start()
    setOuvindo(true)
  }, [])

  useEffect(() => () => {
    querOuvir.current = false
    rec.current?.abort()
  }, [])

  return { ouvindo, final, parcial, erro, comecar, parar }
}
