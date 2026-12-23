import { useState } from 'react'
import { CalendarDays, Check, Sparkles } from 'lucide-react'
import { api } from '../api'
import { diaPorExtenso } from '../util'
import { Cantos, Pontos } from './Pecas'
import CamposVaga from './CamposVaga'

/** Editar vaga, data e descrição da preparação ativa. */
export default function PreparacaoEditar({ painel, onSalvo, onCancelar, onErro }) {
  const [vaga, setVaga] = useState(painel.vaga)
  const [data, setData] = useState(painel.data_entrevista)
  const [descricao, setDescricao] = useState(painel.descricao_vaga)
  const [salvando, setSalvando] = useState(false)
  const mudouData = data && data !== painel.data_entrevista

  async function salvar(e) {
    e.preventDefault()
    setSalvando(true)
    try {
      await api.editarPreparacao({ vaga: vaga.trim(), data_entrevista: data, descricao_vaga: descricao.trim() })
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
      <CamposVaga vaga={vaga} onVaga={setVaga} data={data} onData={setData} descricao={descricao} onDescricao={setDescricao} />
      {mudouData && (
        <p className="campo-dica topo">
          <CalendarDays className="ic" aria-hidden="true" />
          A data muda de {diaPorExtenso(painel.data_entrevista)} para {diaPorExtenso(data)}: a agenda passa a contar até o dia novo.
          Se a data ficar mais perto, as revisões que cairiam depois dela são antecipadas.
        </p>
      )}
      <p className={`campo-dica${mudouData ? '' : ' topo'}`}>
        <Sparkles className="ic" aria-hidden="true" />
        A vaga e a descrição valem para as próximas perguntas da IA e para os simulados. As perguntas que já existem ficam como estão.
      </p>
      <div className="acoes" style={{ marginTop: 16 }}>
        <button className="btn" type="submit" disabled={salvando || vaga.trim().length < 2 || !data}>
          {salvando ? <><Pontos />Salvando…</> : <><Check className="ic" aria-hidden="true" />Salvar</>}
        </button>
        <button className="btn sec" type="button" onClick={onCancelar} disabled={salvando}>Cancelar</button>
      </div>
    </form>
  )
}
