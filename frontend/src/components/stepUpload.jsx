import React from 'react';

export default function StepUpload({ 
  arquivoEnviado, 
  arquivo, 
  dragOver, 
  setDragOver, 
  processarArquivo, 
  trocarArquivo, 
  carregando, 
  fileInputRef 
}) {
  return (
    <section>
      <div className="step-header">
        <div className="step-number active">1</div>
        <span className="step-title">Subir PDF da prova</span>
      </div>

      {!arquivoEnviado ? (
        <div className="card">
          <div className="card-header">
            <div>
              <p className="card-title">Enviar arquivo</p>
              <p className="card-subtitle">Arraste ou selecione um PDF para processar</p>
            </div>
            <span className="badge-info">PDF · máx. 50 MB</span>
          </div>
          <label htmlFor="file-upload" style={{ display: 'block', cursor: 'pointer' }}>
            <div
              className={`upload-area${dragOver ? ' drag-over' : ''}`}
              onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
              onDragLeave={() => setDragOver(false)}
              onDrop={(e) => { 
                e.preventDefault(); 
                setDragOver(false); 
                processarArquivo(e.dataTransfer.files[0]); 
              }}
            >
              <div className="upload-icon">☁</div>
              <p className="upload-title">Arraste seu PDF aqui</p>
              <p className="upload-subtitle">ou clique para selecionar</p>
            </div>
          </label>
          <input
            ref={fileInputRef}
            type="file"
            id="file-upload"
            accept=".pdf"
            style={{ display: 'none' }}
            onChange={(e) => processarArquivo(e.target.files[0])}
          />
        </div>
      ) : (
        <div className="card card-collapsed">
          <div className="collapsed-row">
            <div className="collapsed-file-info">
              <span className="collapsed-icon">✓</span>
              <span className="collapsed-filename">{arquivo?.name}</span>
            </div>
            <button
              className="btn-link"
              onClick={trocarArquivo}
              disabled={carregando}
              title={carregando ? 'Aguarde o processamento terminar' : 'Selecione outro arquivo'}
            >
              ⇄ Trocar arquivo
            </button>
          </div>
        </div>
      )}
    </section>
  );
}