import React, { useState, useEffect, useRef } from 'react';
import * as pdfjsLib from 'pdfjs-dist/legacy/build/pdf.js';

import './styles/base.css';
import './styles/header.css';
import './styles/steps.css';
import './styles/card.css';
import './styles/upload.css';
import './styles/preview.css';
import './styles/select.css';
import './styles/status.css';
import './styles/buttons.css';
import './styles/animations.css';

pdfjsLib.GlobalWorkerOptions.workerSrc =
  'https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.worker.min.js';

const mensagens_processamento = [
  'Lendo páginas do PDF...',
  'Identificando questões e alternativas...',
  'Aplicando regras gramaticais...',
  'Eliminando alternativas incorretas...',
  'Consolidando o gabarito final...',
];

const niveis_explicacao = [
  { value: 'resumido', label: 'Resumido' },
  { value: 'padrao',   label: 'Padrão'   },
  { value: 'detalhado', label: 'Detalhado' },
];

function useArquivoPDF() {
  const [arquivo, setArquivo] = useState(null);
  const [numPaginas, setNumPaginas] = useState(null);
  const [formatoDoc, setFormatoDoc] = useState('—');
  const canvasElRef = useRef(null);
  const arquivoAtualRef = useRef(null);
  const renderizandoRef = useRef(false);
  const pendenteRef = useRef(null);
  const pdfDocRef = useRef(null);
  const renderTaskRef = useRef(null);
  const paginaAtualRef = useRef(1);

  arquivoAtualRef.current = arquivo;

  const renderizar = async (canvasEl, file, numeroPagina = 1) => {
    if (!canvasEl || !file) return;
    if (renderizandoRef.current) {
      pendenteRef.current = { canvasEl, file, numeroPagina }
      return;
    }

    renderizandoRef.current = true;

    try {
      if (!pdfDocRef.current){
        const arrayBuffer = await file.arrayBuffer();
        pdfDocRef.current = await pdfjsLib.getDocument({ data: new Uint8Array(arrayBuffer) }).promise;
        setNumPaginas(pdfDocRef.current.numPages);
        setFormatoDoc('A4');
      }

      const pagina = await pdfDocRef.current.getPage(numeroPagina);
      const viewport = pagina.getViewport({ scale: 1 });
      const escala = 200 / viewport.width;
      const vp = pagina.getViewport({ scale: escala });

      if (renderTaskRef.current) {
        renderTaskRef.current.cancel();
        try {
          await renderTaskRef.current.promise;
        } catch (err) {
          //
        }
        renderTaskRef.current = null;
      }

      canvasEl.width = vp.width;
      canvasEl.height = vp.height;

      const task = pagina.render({ canvasContext: canvasEl.getContext('2d'), viewport: vp});
      renderTaskRef.current = task;
      await task.promise; 
    } catch (err) {
      console.error('Erro ao processar PDF:', err);
      setFormatoDoc('Erro ao processar');
    } finally {
      renderizandoRef.current = false;
      if (pendenteRef.current) {
        const proximo = pendenteRef.current;
        pendenteRef.current = null;
        renderizar(proximo.canvasEl, proximo.file, proximo.numeroPagina);
      }
    }
  };

  useEffect(() => {
    if (canvasElRef.current && arquivo) {
      paginaAtualRef.current = 1;
      renderizar(canvasElRef.current, arquivo);
    }
  }, [arquivo]);

  const canvasRef = (el) => {
    canvasElRef.current = el; 
    if (el && arquivoAtualRef.current) {
      renderizar(el, arquivoAtualRef.current, paginaAtualRef.current);
    }
  };

  const limpar = () => {
    setArquivo(null);
    setNumPaginas(null);
    setFormatoDoc('—');
  };

  const irPara = (numero) => {
    paginaAtualRef.current = numero;
    if (canvasElRef.current) {
      renderizar(canvasElRef.current, arquivoAtualRef.current, numero);
    }
  };

  return { arquivo, setArquivo, numPaginas, formatoDoc, setFormatoDoc, canvasRef, irPara, limpar };
}

function useMensagensProcessamento(ativo) {
  const [indice, setIndice] = useState(0);

  useEffect(() => {
    if (!ativo) { setIndice(0); return; }
    const intervalo = setInterval(() => {
      setIndice((i) => (i + 1) % mensagens_processamento.length);
    }, 2600);
    return () => clearInterval(intervalo);
  }, [ativo]);

  return mensagens_processamento[indice];
}

export default function App() {
  const [passo, setPasso] = useState(1);
  const [carregando, setCarregando] = useState(false);
  const [numQuestoes, setNumQuestoes] = useState(null);
  const [dragOver, setDragOver] = useState(false);
  const [dadosIA, setDadosIA] = useState(null);
  const [paginaAtiva, setPaginaAtiva] = useState(1);
  const [nivelExplicacao, setNivelExplicacao] = useState('padrao');
  const [explicacaoAberta, setExplicacaoAberta] = useState(false);
  const [previewColapsada, setPreviewColapsada] = useState(false);
  const [tempoGeracao, setTempoGeracao] = useState(null);
  const explicacaoRef = useRef(null);
  const fileInputRef = useRef(null);
  const [toast, setToast] = useState(null);

  const { arquivo, setArquivo, numPaginas, formatoDoc, setFormatoDoc, canvasRef, irPara, limpar } =
    useArquivoPDF();
  
  useEffect(() => {
    const fecharAoClicarFora = (e) => {
      if (explicacaoRef.current && !explicacaoRef.current.contains(e.target))
        setExplicacaoAberta(false);
    };
    document.addEventListener('mousedown', fecharAoClicarFora);
    return () => document.removeEventListener('mousedown', fecharAoClicarFora);
  }, []);
  
  const mostrarToast = (mensagem, tipo = 'erro') => {
    setToast({tipo, mensagem});
  };

  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(null), 4000);
    return () => clearTimeout(timer);
  }, [toast]);

  const mensagemProcessamento = useMensagensProcessamento(carregando);
  const arquivoEnviado = passo >= 2;

  const processarArquivo = (file) => {
    if (!file || file.type !== 'application/pdf') {
      mostrarToast('Por favor, envie um arquivo PDF válido.');
      return;
    }
    setArquivo(file);
    setPaginaAtiva(1);
    setPasso(2);
  };

  const trocarArquivo = () => {
    if (carregando) return;
    limpar();
    setNumQuestoes(null);
    setDadosIA(null);
    setPaginaAtiva(1);
    setPasso(1);
    if (fileInputRef.current) fileInputRef.current.value = '';
  };

  const gerarGabarito = async () => {
    if (!arquivo || carregando) return;
    setCarregando(true);
    setFormatoDoc('Processando IA...');
    const inicio = Date.now();

    let usuarioId = localStorage.getItem('usuario_id');
    if (!usuarioId) {
      usuarioId = crypto.randomUUID();
      localStorage.setItem('usuario_id', usuarioId);
    }

    const formData = new FormData();
    formData.append('file', arquivo);
    formData.append('nivel_explicacao', nivelExplicacao);

    try {
      const resposta = await fetch('http://localhost:8000/processar', {
        method: 'POST',
        body: formData,
      });

      if (resposta.ok) {
        const dados = await resposta.json();
        console.log('O que veio do python?', dados);

        if (dados?.questoes_detectadas) {
          setNumQuestoes(dados.questoes_detectadas ?? '—');
          setFormatoDoc(dados.formato_detectado ?? 'A4');
          setDadosIA(dados);
          setTempoGeracao(Math.round((Date.now() - inicio) / 1000));
          setPreviewColapsada(true);
          setPasso(3);
        } else {
          mostrarToast('O python respondeu, mas esqueceu de mandar os dados da IA!');
          setFormatoDoc('Erro de dados nulos');
        }
      } else {
        mostrarToast(`Erro no servidor da IA. Status: ${resposta.status}`);
        setFormatoDoc('Erro');
      }
    } catch (err) {
      console.error('Erro de conexão:', err);
      mostrarToast('Não foi possível conectar. O servidor Python está ligado?');
      setFormatoDoc('Falha na conexão');
    } finally {
      setCarregando(false);
    }
  };

  const baixarGabaritoWord = async () => {
    if (!dadosIA) return;
    try {
      const gabaritoFormatado = dadosIA.gabarito_final.map((questao) => ({
        numero_prova: questao.numero_prova || questao.numero_na_prova,
        tipo: questao.tipo || 'objetiva',
        resposta_ia: questao.resposta_ia,
      }));

      const resposta = await fetch('http://127.0.0.1:8000/baixar-gabarito', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ gabarito_final: gabaritoFormatado }),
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
      mostrarToast('Não foi possível gerar o arquivo Word.');
    }
  };

  const buscarHistorico = async () => {
    const usuarioId = localStorage.getItem('usuario_id');
    if (!usuarioId) {
      mostrarToast('Você ainda não gerou nenhum gabarito nesse dispositivo.');
      return;
    }

    try {
      const resposta = await fetch(`http://localhost:8000/historico/${usuarioId}`);

      if (!resposta.ok) {
        const dados = await resposta.json();
        console.log('Histórico recebido do Python:', dados.historico);

      } else {
        mostrarToast(`Erro ao buscar histórico no servidor. Status: ${resposta.status}`);
      }
    } catch (err) {
      console.error('Erro de conexão ao buscar histórico:', err);
      mostrarToast('Não foi possível conectar. O servidor Python está ligado?');
    }
  };

  return (
    <div className="app-container">
      <header className="app-header">
        <div className="logo-container">
          <div className="logo-icon">G</div>
          <span className="logo-text">Gabarito AI</span>
        </div>
        <button 
          className="btn-new-project" 
          onClick={() => {
            if (carregando) {
              mostrarToast('Aguarde o processamento terminar antes de iniciar um novo projeto.', 'erro');
              return;
            }
            trocarArquivo();
          }}
          disabled={carregando}
          title={carregando ? 'Aguarde o processamento terminar' : 'Iniciar novo projeto'}
          >
          + Novo projeto
        </button>
      </header>
      { toast && (
        <div className={`toast toast-${toast.tipo}`}>
          {toast.mensagem} 
        </div>
      )}

      <main className="main-content">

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
                  onDrop={(e) => { e.preventDefault(); setDragOver(false); processarArquivo(e.dataTransfer.files[0]); }}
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

        {passo >= 2 && (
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
                                onClick={() => {setPaginaAtiva(numero); irPara(numero); }}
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
        )}

        {passo >= 3 && (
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
                    ⬇ Baixar gabarito (.docx)
                  </button>
                  <button className="btn-redo" onClick={trocarArquivo}>Refazer</button>
                </div>
              </div>

              <div className="card-footer">
                <button 
                  className="btn-ghost" 
                  disabled
                  title = "Em breve - ainda estamos construindo essa função"
                  >
                    ⏱️ Ver histórico
                  </button>
                <button className="btn-ghost" onClick={trocarArquivo}>🗑️ Limpar projeto</button>
              </div>
            </div>
          </section>
        )}

      </main>
    </div>
  );
}