import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

// Uma tabela que não cabe nem com hifenização rola dentro da própria caixa, sem alargar o painel.
const componentes = { table: ({ children }) => <div className="tabela"><table>{children}</table></div> }

/** Markdown das aulas, da teoria e do chat, com as tabelas do GFM. */
export default function Markdown({ children }) {
  return <ReactMarkdown remarkPlugins={[remarkGfm]} components={componentes}>{children}</ReactMarkdown>
}
