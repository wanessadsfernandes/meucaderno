import { useState } from 'react'
import { CalendarDays, Check, Sparkles } from 'lucide-react'
import { api } from '../api'
import { diaPorExtenso } from '../util'
import { Cantos, Pontos } from './Pecas'
import CamposVaga from './CamposVaga'

/** Editar vaga, empresa, data e descrição da preparação ativa. */
export default function PreparacaoEditar({ painel, onSalvo, onCancelar, onErro }) {
  const [dados, setDados] = useState(() => ({
    vaga: painel.vaga, empresa: painel.empresa, data_entrevista: painel.data_entrevista, descricao_vaga: painel.descricao_vaga,
  }))
  const [salvando, setSalvando] = useState(false)
  const data = dados.data_entrevista
  const mudouData = data && data !== painel.data_entrevista

  async function salvar(e) {
    e.preventDefault()
    setSalvando(true)
    try {
      await api.editarPreparacao(dados)
      onSalvo()
    } catch (err) {
      onErro(err.message)
      setSalvando(false)
    }
  }

  return (
    <form className="ficha material form prep-form" style={{ '--cor': 'var(--ouro)' }} onSubmit={salvar}>
      <Cantos quantos={2} />
      <h2 className="prep-h2">Dados da entrevista</h2>
      <CamposVaga dados={dados} onMudar={(parte) => setDados((d) => ({ ...d, ...parte }))} />
      {mudouData && (
        <p className="campo-dica topo">
          <CalendarDays className="ic" aria-hidden="true" />
          A data muda de {diaPorExtenso(painel.data_entrevista)} para {diaPorExtenso(data)}: a agenda passa a contar até o dia novo.
          Se a data ficar mais perto, as revisões que cairiam depois dela são antecipadas.
        </p>
      )}
      <p className={`campo-dica${mudouData ? '' : ' topo'}`}>
        <Sparkles className="ic" aria-hidden="true" />
        A vaga, a empresa e a descrição valem para as próximas perguntas da IA e para os simulados. As perguntas que já existem ficam como estão.
      </p>
      <div className="acoes" style={{ marginTop: 16 }}>
        <button className="btn" type="submit" disabled={salvando || dados.vaga.trim().length < 2 || !data}>
          {salvando ? <><Pontos />Salvando…</> : <><Check className="ic" aria-hidden="true" />Salvar</>}
        </button>
        <button className="btn sec" type="button" onClick={onCancelar} disabled={salvando}>Cancelar</button>
      </div>
    </form>
  )
}
