import React from 'react';
import { niveis_explicacao } from '../constants';

export default function StepPreview({
  passo,
  previewColapsada,
  setPreviewColapsada,
  arquivo,
  canvasRef,
  carregando,
  numPaginas,
  paginaAtiva,
  setPaginaAtiva,
  irPara,
  nivelExplicacao,
  setNivelExplicacao,
  explicacaoAberta,
  setExplicacaoAberta,
  explicacaoRef,
  mensagemProcessamento,
  gerarGabarito
}) {
  if (passo < 2) return null;

  return (
    <section>
      <div className="step-header">
        <div className={`step-number ${passo >= 2 ? 'active' : ''}`}>2</div>
        <span className="step-title">Pré-visualização da prova</span>
      </div>

      {!previewColapsada ? (
        <div className="card">
          <div className="card-header">
            <div>
              <p className="card-title">Confira o arquivo enviado</p>
              <p className="card-subtitle">Verifique se é a prova correta antes de gerar</p>
            </div>
            <div className="badge-success">✓ Arquivo válido</div>
          </div>

          <div className="preview-layout">
            <div className="document-preview">
              <p className="section-label">Visualização do conteúdo</p>
              <div className="canvas-wrapper">
                <canvas
                  ref={canvasRef}
                  className="document-mockup"
                  style={{ width: '100%', maxWidth: '200px', display: 'block' }}
                />
                {carregando && (
                  <div className="canvas-overlay">
                    <div className="spinner" />
                  </div>
                )}
              </div>
              <div>
                <p className="section-label" style={{ margin: '8px 0' }}>Páginas detectadas</p>
                <div className="page-thumbnails">
                  {typeof numPaginas === 'number' &&
                    Array.from({ length: Math.min(numPaginas, 8) }, (_, i) => {
                      const numero = i + 1;
                      return (
                        <button
                          key={numero}
                          className={`thumbnail-column ${paginaAtiva === numero ? 'active' : ''}`}
                          onClick={() => { setPaginaAtiva(numero); irPara(numero); }}
                        >
                          <span className="thumbnail">{numero}</span>
                          <span className="thumbnail-label">página {numero}</span>
                        </button>
                      );
                    })}
                  {typeof numPaginas === 'number' && numPaginas > 8 && (
                    <span className="thumbnail-more">+{numPaginas - 8}</span>
                  )}
                  {numPaginas === null && (
                    <span style={{ fontSize: '12px', color: '#888780' }}>Carregando...</span>
                  )}
                </div>
              </div>
            </div>

            <div className="file-details">
              <div className="file-header">
                <div className="file-icon">📄</div>
                <div>
                  <span className="file-extension">PDF</span>
                  <p className="file-name">{arquivo?.name}</p>
                </div>
              </div>

              <div className="metadata-grid metadata-grid-2">
                <div className="metadata-item">
                  <p className="metadata-label">Páginas</p>
                  <p className="metadata-value">{numPaginas ?? '—'}</p>
                </div>
                <div className="metadata-item">
                  <p className="metadata-label">Tamanho</p>
                  <p className="metadata-value">
                    {arquivo ? (arquivo.size / (1024 * 1024)).toFixed(2) + ' MB' : '—'}
                  </p>
                </div>
              </div>

              <div className="info-box" ref={explicacaoRef}>
                <p className="info-box-label">Nível de explicação</p>
                <div className="custom-select">
                  <button
                    type="button"
                    className="custom-select-trigger"
                    onClick={() => setExplicacaoAberta((aberto) => !aberto)}
                    disabled={carregando}
                  >
                    <span>{niveis_explicacao.find((n) => n.value === nivelExplicacao)?.label}</span>
                    <span className={`custom-select-arrow ${explicacaoAberta ? 'open' : ''}`}>▾</span>
                  </button>

                  {explicacaoAberta && (
                    <div className="custom-select-menu">
                      {niveis_explicacao.map((nivel) => (
                        <button
                          key={nivel.value}
                          type="button"
                          className={`custom-select-option ${nivel.value === nivelExplicacao ? 'selected' : ''}`}
                          onClick={() => {
                            setNivelExplicacao(nivel.value);
                            setExplicacaoAberta(false);
                          }}
                        >
                          {nivel.label}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </div>

              <div className="status-bar">
                <div
                  className="status-indicator"
                  style={{ backgroundColor: carregando ? '#FFA500' : '#1D9E75' }}
                />
                <p className="status-message">
                  {carregando
                    ? <span>IA está <strong>processando...</strong> - {mensagemProcessamento}</span>
                    : <span>IA pronta para <strong>processar</strong></span>}
                </p>
              </div>

              <button
                className="btn-download"
                style={{ width: '100%', marginBottom: '10px', flex: 'none' }}
                onClick={gerarGabarito}
                disabled={carregando}
              >
                {carregando ? 'Analisando arquivo...' : 'Gerar Gabarito com IA'}
              </button>
            </div>
          </div>
        </div>
      ) : (
        <div className="card card-collapsed">
          <div className="collapsed-row">
            <div className="collapsed-file-info">
              <span className="collapsed-icon">✓</span>
              <span className="collapsed-filename">{numPaginas ?? '—'} páginas confirmadas</span>
            </div>
            <button className="btn-link" onClick={() => setPreviewColapsada(false)}>
              Revisar
            </button>
          </div>
        </div>
      )}
    </section>
  );
}