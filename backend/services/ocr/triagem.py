import re 
from services.ocr.leitor_pdf import extrair_imagens

def triagem(texto_completo: str, caminho: str) -> dict:
    """
    Isola a seção de inglês do texto completo, divide em questões via Regex
    e mapeia as imagens locais correspondentes a cada página.
    """
    texto_upper = texto_completo.upper()

    # identifica e isola o início e fim da seção de inglês
    inicio_ingles = re.search(r'(L[IÍ]NGUA INGLESA|INGL[EÊ]S|ENGLISH|L[IÍ]NGUA ESTRANGEIRA)', texto_upper)
    if not inicio_ingles: 
        return {"erro": "Matéria de Inglês não encontrada no PDF."}
    
    corte_inicial = inicio_ingles.start()
    fim_ingles = re.search(r'\n--- PÁGINA.*?\n(MATEMÁTICA|PORTUGUÊS|RACIOCÍNIO LÓGICO|CONHECIMENTOS ESPECÍFICOS)', texto_upper[corte_inicial:])
    corte_final = (corte_inicial + fim_ingles.start()) if fim_ingles else len(texto_completo)

    texto_isolado = texto_completo[corte_inicial:corte_final]

    # mapeia os índices de caracteres para descobrir o número real da página
    mapa_paginas = [(m.start(), int(m.group(1))) for m in re.finditer(r'--- PÁGINA (\d+) ---', texto_completo)]

    def descobrir_pagina(posica_absoluta): 
        pag_atual = 1
        for pos, num_pag in mapa_paginas: 
            if pos < posica_absoluta: 
                pag_atual = num_pag
            else:
                break
        return pag_atual - 1  # retorna index baseado em 0 para o PyMuPDF

    # regex robusto para capturar numerações no início da linha (com ou sem recuo)
    padrao_questao = re.compile(r'\b(?:Quest[ãa]o\s*)?(\d+)[\.\-\)]\s*', re.IGNORECASE)
    matches = list(padrao_questao.finditer(texto_isolado))

    questoes = []

    for i, match in enumerate(matches):
        numero_questao = int(match.group(1))
        inicio_q = match.start()

        # define o fim da questão com base no início da próxima
        fim_q = matches[i+1].start() if i + 1 < len(matches) else len(texto_isolado)
        enunciado_completo = texto_isolado[inicio_q:fim_q].strip()

        # define se é objetiva procurando alternativas no início das linhas
        if re.search(r'\b[A-Ea-e][\.\-\)]\s+', enunciado_completo):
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