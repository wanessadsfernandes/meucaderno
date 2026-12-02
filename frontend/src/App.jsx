import React, { useState, useEffect, useRef } from 'react';

// CSS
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
import './styles/sidebar.css';
import './styles/toast.css'

// Hooks
import { useArquivoPDF } from './hooks/useArquivoPDF';
import { useMensagensProcessamento } from './hooks/useMensagensProcessamento';
import { getUsuarioId } from './utils/usuario';

// Components
import Header from './components/header';
import Toast from './components/toast';
import StepUpload from './components/stepUpload';
import StepPreview from './components/stepPreview';
import StepResult from './components/stepResult';
import HistoricoSidebar from './components/historicoSidebar';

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
  const [toast, setToast] = useState(null);
  const [usuarioId] = useState(getUsuarioId());
  const [historicoAberto, setHistoricoAberto] = useState(false);

  const explicacaoRef = useRef(null);
  const fileInputRef = useRef(null);

  const { arquivo, setArquivo, numPaginas, setFormatoDoc, canvasRef, irPara, limpar } = useArquivoPDF();
  const mensagemProcessamento = useMensagensProcessamento(carregando);

  useEffect(() => {
    const fecharAoClicarFora = (e) => {
      if (explicacaoRef.current && !explicacaoRef.current.contains(e.target)) {
        setExplicacaoAberta(false);
      }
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
    setPreviewColapsada(false);
    if (fileInputRef.current) fileInputRef.current.value = '';
  };

  const gerarGabarito = async () => {
    if (!arquivo || carregando) return;
    setCarregando(true);
    setFormatoDoc('Processando IA...');
    const inicio = Date.now();

    const formData = new FormData();
    formData.append('file', arquivo);
    formData.append('nivel_explicacao', nivelExplicacao);
    formData.append('usuario_id', usuarioId);

    try {
      const resposta = await fetch('http://localhost:8000/processar', {
        method: 'POST',
        body: formData,
      });

      if (resposta.ok) {
        const dados = await resposta.json();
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

  return (
    <div className="app-container">
      <Header 
        carregando={carregando} 
        onTrocarArquivo={trocarArquivo} 
        mostrarToast={mostrarToast} 
        onAbrirHistorico={() => setHistoricoAberto(true)}
      />
      
      <Toast toast={toast} />

      <main className="main-content">
        <StepUpload 
          arquivoEnviado={arquivoEnviado}
          arquivo={arquivo}
          dragOver={dragOver}
          setDragOver={setDragOver}
          processarArquivo={processarArquivo}
          trocarArquivo={trocarArquivo}
          carregando={carregando}
          fileInputRef={fileInputRef}
        />

        <StepPreview 
          passo={passo}
          previewColapsada={previewColapsada}
          setPreviewColapsada={setPreviewColapsada}
          arquivo={arquivo}
          canvasRef={canvasRef}
          carregando={carregando}
          numPaginas={numPaginas}
          paginaAtiva={paginaAtiva}
          setPaginaAtiva={setPaginaAtiva}
          irPara={irPara}
          nivelExplicacao={nivelExplicacao}
          setNivelExplicacao={setNivelExplicacao}
          explicacaoAberta={explicacaoAberta}
          setExplicacaoAberta={setExplicacaoAberta}
          explicacaoRef={explicacaoRef}
          mensagemProcessamento={mensagemProcessamento}
          gerarGabarito={gerarGabarito}
        />

        <StepResult 
          passo={passo}
          numQuestoes={numQuestoes}
          nivelExplicacao={nivelExplicacao}
          tempoGeracao={tempoGeracao}
          baixarGabaritoWord={baixarGabaritoWord}
          trocarArquivo={trocarArquivo}
        />
      </main>
      <HistoricoSidebar
        aberto={historicoAberto}
        onFechar={() => setHistoricoAberto(false)}
        usuarioId={usuarioId}
        mostrarToast={mostrarToast}
      />
    </div>
  );
}