// Paleta das áreas: a cor segue a área (slot), nunca a posição num gráfico.
// Validada para daltonismo e contraste sobre o pergaminho.
const CORES = ['#8D6FD6', '#B97F12', '#D9486E', '#3F7FBF', '#3E9A62', '#B36BB0', '#C8693F', '#0F97A8']
// Texto legível sobre cada cor (tinta nas claras, branco no azul).
const TEXTO_SOBRE = ['#2A1B3F', '#2A1B3F', '#2A1B3F', '#fff', '#2A1B3F', '#2A1B3F', '#2A1B3F', '#2A1B3F']
const COR_OUTRAS = '#8E8299'

export const corDaArea = (slot) => (slot == null || slot >= CORES.length ? COR_OUTRAS : CORES[slot])
export const textoSobreArea = (slot) => (slot == null || slot >= CORES.length ? '#fff' : TEXTO_SOBRE[slot])

export const NOME_NIVEL = {
  1: 'lembrar o conceito',
  2: 'explicar com suas palavras',
  3: 'aplicar na prática',
  4: 'comparar e achar erros',
  5: 'resolver casos reais',
}

export function periodoDoDia(data = new Date()) {
  const h = data.getHours()
  if (h < 12) return 'manha'
  if (h < 18) return 'tarde'
  return 'noite'
}

export const SAUDACAO = { manha: 'Bom dia', tarde: 'Boa tarde', noite: 'Boa noite' }

export const plural = (n, um, varios) => `${n} ${n === 1 ? um : varios}`

// Faixas de acerto: as mesmas do backend (estudo.AcertoFraco) e a de "pronto".
export const FAIXAS = [
  { nome: 'Ainda não treinados', classe: 'novo', dica: 'sem respostas ainda', filtro: (a) => a.acerto == null },
  { nome: 'Reforçar', classe: 'fraco', dica: 'menos de 60% de acerto', filtro: (a) => a.acerto != null && a.acerto < 60 },
  { nome: 'Quase lá', classe: 'medio', dica: 'de 60% a 80%', filtro: (a) => a.acerto >= 60 && a.acerto < 80 },
  { nome: 'Pronto', classe: 'forte', dica: '80% ou mais', filtro: (a) => a.acerto >= 80 },
]

const mesmoDia = (a, b) => a.toDateString() === b.toDateString()

/** "Hoje", "Ontem" ou "segunda-feira, 30 de novembro" (com o ano, se não for o atual). */
export function nomeDoDia(data, agora = new Date()) {
  const ontem = new Date(agora)
  ontem.setDate(agora.getDate() - 1)
  if (mesmoDia(data, agora)) return 'Hoje'
  if (mesmoDia(data, ontem)) return 'Ontem'
  const opcoes = { weekday: 'long', day: 'numeric', month: 'long' }
  if (data.getFullYear() !== agora.getFullYear()) opcoes.year = 'numeric'
  return data.toLocaleDateString('pt-BR', opcoes)
}

/** Dia local (AAAA-MM-DD) daqui a n dias. */
export function diaDaqui(n) {
  const d = new Date()
  d.setDate(d.getDate() + n)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** "2027-01-08" vira "8 de janeiro". */
export const diaPorExtenso = (dia) =>
  new Date(`${dia}T12:00:00`).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long' })

/** "14:32" */
export const hora = (data) => data.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
