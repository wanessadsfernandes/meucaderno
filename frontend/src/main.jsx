import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
// Fontes empacotadas (e não do Google Fonts) para funcionar sem internet.
// Fraunces vem inteira (full.css) pelos eixos "SOFT" e "WONK"; das outras, só o latino e os pesos usados.
import '@fontsource-variable/fraunces/full.css'
import '@fontsource/atkinson-hyperlegible/latin-400.css'
import '@fontsource/atkinson-hyperlegible/latin-400-italic.css'
import '@fontsource/atkinson-hyperlegible/latin-700.css'
import '@fontsource/shantell-sans/latin-400.css'
import '@fontsource/shantell-sans/latin-500.css'
import '@fontsource/shantell-sans/latin-500-italic.css'
import '@fontsource/shantell-sans/latin-600.css'
import '@fontsource/shantell-sans/latin-700.css'
import '@fontsource/jetbrains-mono/latin-400.css'
import '@fontsource/jetbrains-mono/latin-500.css'
import './styles/app.css'
import './styles/preparacao.css'
import App from './App.jsx'
import Acesso from './components/Acesso.jsx'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <Acesso>{(menuConta) => <App menuConta={menuConta} />}</Acesso>
  </StrictMode>,
)
