import { useState } from 'react'
import { CircleAlert, Eye, EyeOff } from 'lucide-react'

/** Campo de senha com o botão de mostrar o que foi digitado. */
export function CampoSenha({ id, rotulo, valor, onMudar, erro = false, descricao, desligado, completar = 'current-password', foco }) {
  const [ver, setVer] = useState(false)
  return (
    <div className="login-campo">
      <label htmlFor={id}>{rotulo}</label>
      <div className={`login-senha${erro ? ' com-erro' : ''}`}>
        <input
          id={id}
          type={ver ? 'text' : 'password'}
          value={valor}
          onChange={(e) => onMudar(e.target.value)}
          disabled={desligado}
          autoComplete={completar}
          autoFocus={foco}
          aria-invalid={erro || undefined}
          aria-describedby={descricao}
          required
        />
        <button type="button" onClick={() => setVer((v) => !v)} disabled={desligado} aria-label="Mostrar a senha" aria-pressed={ver}>
          {ver ? <EyeOff className="ic" aria-hidden="true" /> : <Eye className="ic" aria-hidden="true" />}
        </button>
      </div>
    </div>
  )
}

/** Mensagem de erro das telas de login e do menu da conta. */
export function Erro({ id, children }) {
  return <p id={id} className="login-erro" role="alert"><CircleAlert className="ic" aria-hidden="true" />{children}</p>
}
