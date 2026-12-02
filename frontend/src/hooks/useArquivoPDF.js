import { useState, useEffect, useRef } from 'react';
import * as pdfjsLib from 'pdfjs-dist/legacy/build/pdf.js';

pdfjsLib.GlobalWorkerOptions.workerSrc =
  'https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.worker.min.js';

export function useArquivoPDF() {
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
        } catch (err) {}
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
    pdfDocRef.current = null;
  };

  const irPara = (numero) => {
    paginaAtualRef.current = numero;
    if (canvasElRef.current) {
      renderizar(canvasElRef.current, arquivoAtualRef.current, numero);
    }
  };

  return { arquivo, setArquivo, numPaginas, formatoDoc, setFormatoDoc, canvasRef, irPara, limpar };
}