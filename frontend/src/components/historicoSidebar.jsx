import React, { useEffect, useState } from 'react';

export default function HistoricoSidebar({ aberto, onFechar, usuarioId, mostrarToast }) {
  const [carregando, setCarregando] = useState(false);
  const [historico, setHistorico] = useState([]);
  const [baixandoId, setBaixandoId] = useState(null);

  useEffect(() => {
    if (!aberto) return;

    const buscarHistorico = async () => {
      setCarregando(true);
      try {
        const resposta = await fetch(`http://localhost:8000/historico/${usuarioId}`);
        if (!resposta.ok) throw new Error(`Erro: ${resposta.status}`);
        const dados = await resposta.json();
        console.log('historico recebido:', dados.historico);
        setHistorico(dados.historico ?? []);
      } catch (err) {
        console.error('Erro ao buscar histórico:', err);
        mostrarToast('Não foi possível carregar o histórico.');
      } finally {
        setCarregando(false);
      }
    };

    buscarHistorico();
  }, [aberto, usuarioId, mostrarToast]);

  const formatarData = (data) => {
    const d = new Date(data.replace(' ', 'T'));
    if (isNaN(d)) return data;
    return d.toLocaleDateString('pt-BR', { day: '2-digit', month: 'short' });
  };

  const corPorNivel = {
    resumido: '#AFA9EC', 
    padrao: '#534AB7',
    detalhado: '#085041'
  };

  const labelPorNivel = {
    resumido: 'resumido',
    padrao: 'padrão',
    detalhado: 'detalhado'
  };

  const baixarItem = async (item) => {
    setBaixandoId(item.id_banco);
    try {
      const gabaritoFormatado = item.gabarito.gabarito_final.map((questao) => ({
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
      link.setAttribute('download', `Gabarito_${item.nome_arquivo.replace(/\.pdf$/i, '')}.docx`);
      document.body.appendChild(link);
      link.click();
      link.parentNode.removeChild(link);
      window.URL.revokeObjectURL(url);
    } catch (err) {
      console.error('Erro ao baixar gabarito do histórico:', err);
      mostrarToast('Não foi possível baixar esse gabarito.');
    } finally {
      setBaixandoId(null);
    }
  };

  return (
    <>
      <div
        className={`sidebar-overlay ${aberto ? 'aberto' : ''}`}
        onClick={onFechar}
      />
      <aside className={`historico-sidebar ${aberto ? 'aberto' : ''}`}>
        <div className="historico-header">
          <span className="historico-titulo">Histórico de gabaritos</span>
          <button className="historico-fechar" onClick={onFechar} aria-label="Fechar histórico">
            ✕
          </button>
        </div>

        {!carregando && (
          <p className="historico-contagem">
            {historico.length} {historico.length === 1 ? 'prova processada' : 'provas processadas'}
          </p>
        )}

        <div className="historico-lista">
          {carregando && (
            <div className="historico-carregando">
              <div className="spinner" />
              <span>Carregando histórico...</span>
            </div>
          )}

          {!carregando && historico.length === 0 && (
            <div className="historico-vazio">
              <p className="historico-vazio-titulo">Nenhum gabarito ainda</p>
              <p className="historico-vazio-texto">
                Provas que você processar vão aparecer aqui.
              </p>
            </div>
          )}

          {!carregando && historico.map((item) => (
            <div 
              className="historico-item" 
              key={item.id_banco}
              style={{ borderLeftColor: corPorNivel[item.nivel_explicacao] ?? '#CECBF6' }}
            >
              <div className="historico-item-info">
                <p className="historico-item-nome">{item.nome_arquivo}</p>
                <p className="historico-item-meta">
                  {formatarData(item.data)} · {item.gabarito?.questoes_detectadas ?? item.gabarito?.gabarito_final?.length ?? 0} questões
                  {item.nivel_explicacao && ` · ${labelPorNivel[item.nivel_explicacao]}`}
                </p>
              </div>
              <button
                className="historico-item-baixar"
                onClick={() => baixarItem(item)}
                disabled={baixandoId === item.id_banco}
                aria-label={`Baixar gabarito de ${item.nome_arquivo}`}
                title="Baixar .docx"
              >
                {baixandoId === item.id_banco ? '…' : '⬇'}
              </button>
            </div>
          ))}
        </div>
      </aside>
    </>
  );
}