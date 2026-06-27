import re 
from services.ocr.leitor_pdf import extrair_imagens
import unicodedata

def higienizar_texto(texto: str) -> str: 
    """
    Remove caracteres invisíveis (como zero-width spaces e soft hyphens) comuns em PDFs
    """
    if not texto: return ""

    invisiveis = ['\u200b', '\u200c', '\u200d', '\xad', '\ufeff']
    for char in invisiveis: 
        texto = texto.replace(char, '')
    return texto

def remover_acentos(texto: str) -> str: 
    """
    Remove acentos e caracteres especiais do texto
    """
    if not texto: return ""

    return unicodedata.normalize('NFKD', texto).encode('ASCII', 'ignore').decode('utf-8')


def triagem(texto_completo: str, caminho: str) -> dict:
    """
    Isola a seção de inglês do texto completo, divide em questões via Regex
    e mapeia as imagens locais correspondentes a cada página.
    """
    if not texto_completo: 
        return {"erro": "Nenhuma texto foi fornecido para a triagem"}

    texto_base = higienizar_texto(texto_completo)
    texto_busca = remover_acentos(texto_base.upper())

    # identifica e isola o início e fim da seção de inglês
    inicio_ingles = re.search(r'(LINGUA INGLESA|INGLES|ENGLISH|LINGUA ESTRANGEIRA)', texto_busca)

    if not inicio_ingles: 
        print("DEBUG: ", repr(texto_busca[:200]))
        return {"erro": "Matéria de Inglês não encontrada no PDF."}
    
    corte_inicial = inicio_ingles.start()

    fim_ingles = re.search(r'\n--- PAGINA.*?\n(MATEMATICA|PORTUGUES|RACIOCINIO LOGICO|CONHECIMENTOS ESPECIFICOS)', texto_busca[corte_inicial:])
    corte_final = (corte_inicial + fim_ingles.start()) if fim_ingles else len(texto_completo)

    texto_isolado = texto_base[corte_inicial:corte_final]

    # mapeia os índices de caracteres para descobrir o número real da página
    mapa_paginas = [(m.start(), int(m.group(1))) for m in re.finditer(r'--- PÁGINA (\d+) ---', texto_busca)]

    def descobrir_pagina(posica_absoluta): 
        pag_atual = 1
        for pos, num_pag in mapa_paginas: 
            if pos < posica_absoluta: 
                pag_atual = num_pag
            else:
                break
        return pag_atual - 1  # retorna index baseado em 0 para o PyMuPDF

    # regex robusto para capturar numerações no início da linha (com ou sem recuo)
    padrao_questao = re.compile(r'^\s*(?:#+\s*)?(?:\*\*)?(?:Quest[ãa]o\s*)?(\d+)\s*[\.\-\)\]:–—]*\s*(?:\*\*)?', re.IGNORECASE | re.MULTILINE)
    matches = list(padrao_questao.finditer(texto_isolado))

    questoes = []

    for i, match in enumerate(matches):
        numero_questao = int(match.group(1))
        inicio_q = match.start()

        # define o fim da questão com base no início da próxima
        fim_q = matches[i+1].start() if i + 1 < len(matches) else len(texto_isolado)
        enunciado_completo = texto_isolado[inicio_q:fim_q].strip()

        # define se é objetiva procurando alternativas no início das linhas
        if re.search(r'^\s*(?:\*\s*)?[A-Ea-e][\.\-\)]\s+', enunciado_completo, re.MULTILINE):
            tipo = "objetiva"
        else: 
            tipo = "discursiva"
        
        # calcula a página exata da questão no documento original
        posicao_real = corte_inicial + inicio_q
        indice_pagina = descobrir_pagina(posicao_real)

        # executa o recorte e salvamento local das imagens da página
        caminhos_imagens = extrair_imagens(caminho, indice_pagina, numero_questao)

        questoes.append({
            "numero_prova": numero_questao,
            "tipo": tipo,
            "enunciado_completo": enunciado_completo,
            "caminhos_imagens_locais": caminhos_imagens
        })
    
    return {
        "quantidade_ingles": len(questoes), 
        "questoes_ingles": questoes
    }