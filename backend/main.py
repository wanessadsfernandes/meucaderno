import sys
import os 
import io 

from fastapi import FastAPI, UploadFile, File, Form, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import StreamingResponse 

from docx import Document
from data.database import iniciar_banco, salvar_prova
from services.ocr.leitor_pdf import extrair_texto
from services.ocr.triagem import triagem
from services.chat import analisar_questao

import services.client as config

from pydantic import BaseModel
from typing import List, Union

app = FastAPI()
iniciar_banco()

app.add_middleware(
    CORSMiddleware, 
    allow_origins = ["*"], 
    allow_credentials = True, 
    allow_methods = ["*"], 
    allow_headers=["*"]
)
@app.on_event("startup")
async def iniciar_servicos(): 
    print("Iniciando o servidor e configurando o cliente do GEMINI!")
    config.inicializar_cliente_gemini()

    if not config.GEMINI_AVAILABLE:
        print("AVISO: O cliente do Gemini não está disponível. Verifique a configuração da chave de API e a conectividade.")

@app.get("/")
def ler_raiz():
    return {"mensagem": "Servidor do Gabarito IA está online!"}

@app.post("/processar")
async def processar_pdf(
    file: UploadFile = File(...),
    nivel_explicacao: str = Form("padrao"),
    usuario_id: str = Form(...)
    ): 
    
    if file.content_type != "application/pdf": 
        raise HTTPException(status_code=400, detail="O arquivo deve ser um PDF.")

    conteudo_bytes = await file.read()

    caminho_temporario = f"temp_{file.filename}"
    with open(caminho_temporario, "wb") as f: 
        f.write(conteudo_bytes)

    try: 
        print("Extraindo o texto completo (com suporte nativo e OCR)...")
        resultado_extracao = extrair_texto(conteudo_bytes)
        texto = resultado_extracao["texto_completo"]

        print("TEXTO BRUTO LIDO:\n", texto[:1000]) 

        print("Mapeando a prova e isolando a seção de inglês")
        mapping = triagem(texto, caminho_temporario)

        if "erro" in mapping: 
            raise Exception(f"Falha na triagem: {mapping['erro']}")
        
        quantidade = mapping.get("quantidade_ingles", 0)
        questoes = mapping.get("questoes_ingles", [])

        print(f"Sucesso! Foram detectadas {quantidade} questões de inglês. Iniciando análise detalhada...")

        gabarito = []

        for questao in questoes: 
            print(f"Corrigindo questão {questao['numero_prova']} ({questao['tipo']})...")
            resultado = analisar_questao(
                questao['enunciado_completo'], 
                questao.get('caminhos_imagens_locais', []),
                nivel_explicacao=nivel_explicacao
                )

            gabarito.append({
                "numero_prova": questao['numero_prova'],
                "tipo": questao['tipo'],
                "resposta_ia": resultado
            })
            

        resposta_ia = {
            "status": "sucesso",
            "questoes_detectadas": quantidade,
            "formato_detectado": "Prova com seção de inglês claramente identificada",
            "gabarito_final": gabarito
        }

        salvar_prova(usuario_id, file.filename, resposta_ia, nivel_explicacao)

        return resposta_ia
    
    except Exception as e: 
        import traceback
        traceback.print_exc()
        raise HTTPException(status_code=500, detail=f"Erro ao processar o PDF: {str(e)}")
    finally:
        if os.path.exists(caminho_temporario):
            os.remove(caminho_temporario)

class QuestaoGabarito(BaseModel): 
    numero_prova: int 
    tipo: str
    resposta_ia: Union[dict, str]

class GabaritoPayload(BaseModel): 
    gabarito_final: List[QuestaoGabarito]        

@app.post("/baixar-gabarito")
async def baixar_gabarito(payload: GabaritoPayload): 
    doc = Document()
    doc.add_heading('Análise e Resolução - Inglês', 0)
    doc.add_paragraph('Este é o resultado do processamento da sua prova. Abaixo estão as respostas detectadas:')

    for questao in payload.gabarito_final: 
        num = str(questao.numero_prova).zfill(2)
        resp_ia = questao.resposta_ia

        if isinstance(resp_ia, dict): 
            letra_correta = resp_ia.get('alternativa_correta', 'N/A')
            explicacao = resp_ia.get('resolucao_detalhada', 'Sem explicação.')
        else: 
            letra_correta = 'N/A'
            explicacao = str(resp_ia)
        
        doc.add_paragraph(f'Questão {num}: Alternativa {letra_correta}')
        doc.add_paragraph(f'Resolução: {explicacao}\n')
    
    buffer = io.BytesIO()
    doc.save(buffer)
    buffer.seek(0)

    return StreamingResponse(
        buffer, 
        media_type='application/vnd.openxmlformats-officedocument.wordprocessingml.document',
        headers={'Content-Disposition': 'attachment; filename="gabarito_comentado.docx"'}
    )

@app.get("/historico/{usuario_id}")
async def obter_historico(usuario_id: str): 
    import sqlite3
    import json 

    conn = sqlite3.connect("historico.db")
    cursor = conn.cursor()

    cursor.execute("SELECT id, nome_arquivo, gabarito_json, nivel_explicacao, data_criacao FROM provas WHERE usuario_id = ?", (usuario_id,))
    registros = cursor.fetchall()
    conn.close()

    historico = []
    for reg in registros: 
        historico.append({
            "id_banco": reg[0], 
            "nome_arquivo": reg[1], 
            "gabarito": json.loads(reg[2]), 
            "nivel_explicacao": reg[3],
            "data": reg[4]
        })
    
    return {"historico": historico}