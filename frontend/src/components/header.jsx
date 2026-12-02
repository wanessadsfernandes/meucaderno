import React from 'react';

export default function Header({ carregando, onTrocarArquivo, mostrarToast, onAbrirHistorico }) {
  return (
    <header className="app-header">
      <div className="logo-container">
        <div className="logo-icon">G</div>
        <span className="logo-text">Gabarito AI</span>
      </div>

      <div className="header-actions">
        <button
          className="btn-historico"
          onClick={() => {
            if (carregando) {
              mostrarToast('Aguarde o processamento terminar para consultar o histórico.', 'erro');
              return;
            }
            onAbrirHistorico();
          }}
          disabled={carregando}
          title={carregando ? 'Aguarde o processamento terminar' : 'Ver histórico de gabaritos'}
        >
          🕘 Histórico
        </button>

        <button 
          className="btn-new-project" 
          onClick={() => {
            if (carregando) {
              mostrarToast('Aguarde o processamento terminar antes de iniciar um novo projeto.', 'erro');
              return;
            }
            onTrocarArquivo();
          }}
          disabled={carregando}
          title={carregando ? 'Aguarde o processamento terminar' : 'Iniciar novo projeto'}
        >
          + Novo projeto
        </button>
      </div>
    </header>
  );
}