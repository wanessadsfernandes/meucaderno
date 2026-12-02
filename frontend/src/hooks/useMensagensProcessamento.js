import { useState, useEffect } from 'react';
import { mensagens_processamento } from '../constants';

export function useMensagensProcessamento(ativo) {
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

  return mensagens_processamento[indice];
}