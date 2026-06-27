import fitz 
import io 

import pymupdf4llm
import pytesseract
from PIL import Image
import os 

pytesseract.pytesseract.tesseract_cmd = r'C:\Program Files\Tesseract-OCR\tesseract.exe'

def ler_pagina(pagina_fitz) -> str: 
    """
    Transforma uma pagina em imagem e extrai o texto com OCR local
    """

    # aplica um zoo na pagina para melhorar a resolução do OCR
    matriz = fitz.Matrix(3, 3)
    px = pagina_fitz.get_pixmap(matrix=matriz)

    img = Image.open(io.BytesIO(px.tobytes("png")))

    texto_extraido = pytesseract.image_to_string(img, lang="por+eng")

    return texto_extraido.strip()

def extrair_texto(conteudo_bytes: bytes) -> dict: 
    doc = fitz.open(stream=conteudo_bytes, filetype="pdf")

    total_paginas = len(doc)
    paginas_texto = {}
    texto_total = ""
    paginas_vazias = 0

    dados_pagina = pymupdf4llm.to_markdown(doc, page_chunks=True)

    for index, pagina in enumerate(dados_pagina):
        numero_pagina = index + 1
        texto_pagina = pagina.get("text", "").strip()

        if len(texto_pagina) < 100: 
            paginas_vazias += 1
            print(f"Lendo página {numero_pagina} via OCR (escaneando)...")
            texto_pagina = ler_pagina(doc[index])

        paginas_texto[numero_pagina] = texto_pagina
        texto_total += f"\n--- PÁGINA {numero_pagina} ---\n{texto_pagina}\n"
    
    escaneado = paginas_vazias == total_paginas 

    return {
        "escaneado": escaneado, 
        "total_paginas": total_paginas, 
        "texto_completo": texto_total.strip(),
        "paginas": paginas_texto
    }

def extrair_imagens(caminho: str, numero_pag: int, numero_quest: int) -> list: 
    """
    Acessa uma pagina específica do PDF, salva localmente as imagens presentes nela e retorna uma lista com os caminho
    """
    destino = "backend/services/ocr/imagens_temporarias"
    os.makedirs(destino, exist_ok=True)

    caminhos_salvos = []

    try: 
        doc = fitz.open(caminho)
        pagina = doc[numero_pag] 
        lista_imagens = pagina.get_images(full=True)

        if not lista_imagens: 
            doc.close()
            return caminhos_salvos

        for indice, img_info in enumerate(lista_imagens): 
            xref = img_info[0]
            base_image = doc.extract_image(xref)
            bytes_imagem = base_image["image"]
            extensao = base_image["ext"]

            nome_arquivo = f"q{numero_quest}_pag{numero_pag}_img{indice}.{extensao}"
            caminho_completo = os.path.join(destino, nome_arquivo)

            with open(caminho_completo, "wb") as f: 
                f.write(bytes_imagem)
            
            caminhos_salvos.append(caminho_completo)
        
        doc.close()
    
    except Exception as e: 
        print(f"Erro ao tentar salvar imagens da questão {numero_quest}: {e}")
    
    return caminhos_salvos