import React from 'react';
import { niveis_explicacao } from '../constants';
import { Download } from 'lucide-react';

export default function StepResult({
  passo,
  numQuestoes,
  nivelExplicacao,
  tempoGeracao,
  baixarGabaritoWord,
  trocarArquivo
}) {
  if (passo < 3) return null;

  return (
    <section>
      <div className="step-header">
        <div className="step-number active">3</div>
        <span className="step-title">Gabarito gerado</span>
      </div>
      <div className="card card-resultado">
        <div className="card-header">
          <div>
            <p className="card-title">Gabarito da prova</p>
          </div>        
          <div className="badge-success">✓ Concluído</div>
        </div>

        <div className="result-body">
          <div className='result-file-row'>
            <div className='file-icon'>📄</div>
            <div>
              <p className='result-file-name'>GabaritoProva.docx</p>
              <p className='result-file-meta'>
                {numQuestoes ?? '-'} questões · explicação {niveis_explicacao.find((n) => n.value === nivelExplicacao)?.label?.toLocaleLowerCase()} · gerado em {tempoGeracao ?? '-'}s
              </p>
            </div>
          </div>

          <div className="action-buttons">
            <button className="btn-download" onClick={baixarGabaritoWord}>
              <Download size={16} /> Baixar gabarito (.docx)
            </button>
            <button className="btn-redo" onClick={trocarArquivo}>Refazer</button>
          </div>
        </div>

      </div>
    </section>
  );
}