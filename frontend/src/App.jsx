import React, { useState, useEffect, useRef } from 'react';
import * as pdfjsLib from 'pdfjs-dist/legacy/build/pdf.js';
import './App.css';

pdfjsLib.GlobalWorkerOptions.workerSrc =
  'https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.worker.min.js';

const mensagens_processamento = [
  'Lendo páginas do PDF...',
  'Identificando questões e alternativas...',
  'Aplicando regras gramaticais...',
  'Eliminando alternativas incorretas...',
  'Consolidando o gabarito final...',
]

function useArquivoPDF() {
  const [arquivo, setArquivo] = useState(null);
  const [numPaginas, setNumPaginas] = useState(null);
  const [formatoDoc, setFormatoDoc] = useState('—');
  const canvasRef = useRef(null);

  useEffect(() => {
    if (!arquivo) return;

    const renderizar = async () => {
      try {
        const arrayBuffer = await arquivo.arrayBuffer();
        const pdf = await pdfjsLib.getDocument({ data: new Uint8Array(arrayBuffer) }).promise;
        setNumPaginas(pdf.numPages);
        setFormatoDoc('A4');

        const pagina = await pdf.getPage(1);
        const viewport = pagina.getViewport({ scale: 1 });
        const escala = 200 / viewport.width;
        const vp = pagina.getViewport({ scale: escala });

        const canvas = canvasRef.current;
        if (!canvas) return;
        canvas.width = vp.width;
        canvas.height = vp.height;
        await pagina.render({ canvasContext: canvas.getContext('2d'), viewport: vp }).promise;
      } catch (err) {
        console.error('Erro ao processar PDF:', err);
        setFormatoDoc('Erro ao processar');
      }
    };

    renderizar();
  }, [arquivo]);

  const limpar = () => {
    setArquivo(null);
    setNumPaginas(null);
    setFormatoDoc('—');
  };

  return { arquivo, setArquivo, numPaginas, formatoDoc, setFormatoDoc, canvasRef, limpar };
}

function useMensagensProcessamento(ativo) {
  const [indice, setIndice] = useState(0); 
  
  useEffect(() => {
    if (!ativo) {
      setIndice(0); 
      return;
    }
    const intervalo = setInterval(() => {
      setIndice((i) => (i + 1) % mensagens_processamento.length);
    }, 2600);
    return () => clearInterval(intervalo);
  }, [ativo]);

  return mensagens_processamento[indice]

}

export default function App() {
  const [passo, setPasso] = useState(1);
  const [carregando, setCarregando] = useState(false);
  const [numQuestoes, setNumQuestoes] = useState(null);
  const [dragOver, setDragOver] = useState(false);
  const [dadosIA, setDadosIA] = useState(null); 
  
  const fileInputRef = useRef(null);

  const { arquivo, setArquivo, numPaginas, formatoDoc, setFormatoDoc, canvasRef, limpar } =
    useArquivoPDF();
  
  const mensagemProcessamento = useMensagensProcessamento(carregando)

  const arquivoEnviado = passo >= 2;

  const processarArquivo = (file) => {
    if (!file || file.type !== 'application/pdf') {
      alert('Por favor, envie um arquivo PDF válido.');
      return;
    }
    setArquivo(file);
    setPasso(2);
  };

  const aoSelecionarArquivo = (e) => {
    processarArquivo(e.target.files[0]);
  };

  const aoDrop = (e) => {
    e.preventDefault();
    setDragOver(false);
    processarArquivo(e.dataTransfer.files[0]);
  };

  const trocarArquivo = () => {
    if (carregando) return;
    limpar();
    setNumQuestoes(null);
    setDadosIA(null);
    setPasso(1);
    if (fileInputRef.current) fileInputRef.current.value = '';
  };

  const resetar = () => {
    trocarArquivo();
  };

  const gerarGabarito = async () => {
    if (!arquivo || carregando) return;

    setCarregando(true);
    setFormatoDoc('Processando IA...');

    const formData = new FormData();
    formData.append('file', arquivo);

    try {
      const resposta = await fetch('http://localhost:8000/processar', {
        method: 'POST',
        body: formData,
      });

      if (resposta.ok) {
        const dados = await resposta.json();
      
        console.log("O que veio do python?", dados); 

        if (dados && dados.questoes_detectadas) {
          setNumQuestoes(dados.questoes_detectadas ?? '—');
          setFormatoDoc(dados.formato_detectado ?? 'A4');
          
          // SALVANDO O JSON NO ESTADO NOVO:
          setDadosIA(dados);
          
          setPasso(3);
        } else {
          alert("O python respondeu, mas esqueceu de mandar os dados da IA!");
          setFormatoDoc("Erro de dados nulos");
        }
      } else {
        alert(`Erro no servidor da IA. Status: ${resposta.status}`);
        setFormatoDoc('Erro');
      }
    } catch (err) {
      console.error('Erro de conexão:', err);
      alert('Não foi possível conectar. O servidor Python está ligado?');
      setFormatoDoc('Falha na conexão');
    } finally {
      setCarregando(false);
    }
  };

  // pega o JSON salvo no estado e envia para o Python gerar o Word
  const baixarGabaritoWord = async () => {
    if (!dadosIA) return;
    
    try {
      const gabaritoFormatado = dadosIA.gabarito_final.map(questao => ({
        numero_prova: questao.numero_prova || questao.numero_na_prova,
        tipo: questao.tipo || "objetiva", 
        resposta_ia: questao.resposta_ia
      }));

      const resposta = await fetch('http://127.0.0.1:8000/baixar-gabarito', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ gabarito_final: gabaritoFormatado }) 
      });

      if (!resposta.ok) throw new Error(`Erro: ${resposta.status}`);

      const blob = await resposta.blob();
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', 'GabaritoProva.docx'); 
      document.body.appendChild(link);
      link.click();
      link.parentNode.removeChild(link);
      window.URL.revokeObjectURL(url);

    } catch (err) {
      console.error('Erro ao baixar Word:', err);
      alert('Não foi possível gerar o arquivo Word.');
    }
  };

  return (
    <div className="app-container">
      <header className="app-header">
        <div className="logo-container">
          <div className="logo-icon">G</div>
          <span className="logo-text">Gabarito AI</span>
        </div>
        <button className="btn-new-project" onClick={resetar}>
          + Novo projeto
        </button>
      </header>

      <main className="main-content">

        {/* Passo 1 — Upload */}
        <section>
          <div className="step-header">
            <div className={`step-number ${passo >= 1 ? 'active' : ''}`}>1</div>
            <span className="step-title">Subir PDF da prova</span>
          </div>

          {!arquivoEnviado ? (<div className="card">
            <div className="card-header">
              <div>
                <p className="card-title">Enviar arquivo</p>
                <p className="card-subtitle">Arraste ou selecione um PDF para processar</p>
              </div>
              <span className="badge-info">PDF · máx. 50 MB</span>
            </div>
            <label htmlFor="file-upload" style={{ display: 'block', cursor: 'pointer' }}>
              <div
                className={`upload-area ${dragOver ? 'drag-over' : ''}`}
                onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
                onDragLeave={() => setDragOver(false)}
                onDrop={aoDrop}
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
              onChange={aoSelecionarArquivo}
            />
          </div>) : (
            <div className="card card-collapsed">
              <div className="collapsed-row">
                <div className="collapsed-file-info">
                  <span className="collapsed-icon">✓</span>
                  <span className='collapsed-filename'>{arquivo?.name}</span>
                </div>
                <button 
                  className="btn-link"
                  onClick={trocarArquivo}
                  disabled={carregando}
                  title={carregando ? 'Aguarde o processamento terminar' : 'Selecione outro arquivo' }
                >
                 ⇄ Trocar arquivo
                </button>
              </div>
            </div>
          )}
        </section>

        {/* Passo 2 — Preview */}
        {passo >= 2 && (
          <section>
            <div className="step-header">
              <div className={`step-number ${passo >= 2 ? 'active' : ''}`}>2</div>
              <span className="step-title">Pré-visualização da prova</span>
            </div>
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
                    { carregando && (
                      <div className="canvas-overlay">
                        <div className="spinner"/>
                      </div>
                    )}
                  </div>
                  <div>
                    <p className="section-label" style={{ margin: '8px 0' }}>Páginas detectadas</p>
                    <div className="page-thumbnails">
                      {typeof numPaginas === 'number' &&
                        Array.from({ length: Math.min(numPaginas, 8) }, (_, i) => (
                          <div key={i} className="thumbnail">{i + 1}</div>
                        ))}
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

                  <div className="status-bar">
                    <div
                      className="status-indicator"
                      style={{ backgroundColor: carregando ? '#FFA500' : '#1D9E75' }}
                    />
                    <p className="status-message">
                      {carregando
                        ? <span>IA está <strong>processando...</strong></span>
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
                  <button className="btn-swap-file" onClick={trocarArquivo}>
                    ⇄ Trocar arquivo
                  </button>
                </div>
              </div>
            </div>
          </section>
        )}

        {/* Passo 3 — Resultado */}
        {passo >= 3 && (
          <section>
            <div className="step-header">
              <div className="step-number active">3</div>
              <span className="step-title">Gabarito gerado</span>
            </div>
            <div className="card">
              <div className="card-header">
                <div>
                  <p className="card-title">Gabarito da prova</p>
                  <p className="card-subtitle">Pronto para download</p>
                </div>
                <div className="badge-success">✓ Gerado com sucesso</div>
              </div>
              <div className="result-body">
                <div className="action-buttons">
                  
                  {/* BOTÃO ATUALIZADO: Chama a função que envia o POST pro FastAPI */}
                  <button className="btn-download" onClick={baixarGabaritoWord}>
                    Baixar gabarito (.docx)
                  </button>
                  
                  <button className="btn-redo" onClick={resetar}>Refazer</button>
                </div>
              </div>
              <div className="card-footer">
                <div className="ai-status">
                  <div className="status-indicator" style={{ backgroundColor: '#1D9E75' }} />
                  <span>IA: <strong>Concluído</strong></span>
                </div>
                <div className="footer-actions">
                  <button className="btn-ghost" onClick={resetar}>🗑️ Limpar projeto</button>
                  <button className="btn-ghost">⏱️ Ver histórico</button>
                </div>
              </div>
            </div>
          </section>
        )}

      </main>
    </div>
  );
}