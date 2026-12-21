// Arquivos de material (PDF, texto ou foto): o que o backend aceita, conferido antes de enviar.

export const ACEITOS = '.pdf,.txt,.md,.markdown,image/png,image/jpeg,image/gif,image/webp'
const MAX_PDF = 20 * 1024 * 1024
const MAX_IMAGEM = 5 * 1024 * 1024

export function tamanhoArquivo(bytes) {
  return bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

/** Confere o arquivo antes de enviar; devolve a mensagem de erro ou null. */
export function problemaNoArquivo(arquivo) {
  const nome = arquivo.name.toLowerCase()
  const pdf = arquivo.type === 'application/pdf' || nome.endsWith('.pdf')
  const imagem = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'].includes(arquivo.type)
  const texto = /\.(txt|md|markdown)$/.test(nome)
  if (!pdf && !imagem && !texto) return 'Formato não aceito. Envie PDF, TXT, Markdown ou uma imagem PNG, JPG, GIF ou WebP.'
  if (pdf && arquivo.size > MAX_PDF) return 'O PDF passa de 20 MB. Envie só as páginas que quer estudar.'
  if (imagem && arquivo.size > MAX_IMAGEM) return 'A imagem passa de 5 MB. Tire a foto com menos resolução ou recorte a página.'
  return null
}
