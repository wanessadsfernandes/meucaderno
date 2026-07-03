import os 
import json 
import time 
from google import genai 
from google.genai import types
import services.client as config

def analisar_questao(texto_questao: str, caminhos_imagens: list = None, nivel_explicacao: str = "padrao") -> dict:
    """
    Função responsável por analisar uma questão, utilizando o modelo Gemini do Google.
    A resposta é gerada de acordo com o nível de detalhamento solicitado pelo usuário, que pode ser "básico", "intermediário" ou "avançado".
    A função retorna um dicionário contendo a alternativa correta e a explicação.
    """
    
    max_tentativa = 3

    if caminhos_imagens is None: 
        caminhos_imagens = []
    
    arquivos_gemini = []

    try:
        # upload de imagens quando é solicitado em uma questão 
        for caminho in caminhos_imagens:
            if os.path.exists(caminho):
                print(f"Subindo imagem de apoio para a IA: {caminho}")
                arquivo_gemini = config.client.files.upload(file=caminho)
                arquivos_gemini.append(arquivo_gemini)

        # explicacão resumida 
        if nivel_explicacao == "resumido": 
            prompt_resumido = f"""
            Resolva a questão abaixo de forma ultra-rápida e objetiva, sem explicações detalhadas. Apenas indique a alternativa correta e uma breve justificativa de 1-2 linhas.
            Retorne UM ÚNICO OBJETO JSON com as chaves: 
            {{
                "alternativa_correta": "(Apenas a letra, ex: "A")",
                "resolucao_detalhada": "(Explicação clara e objetiva do porquê a resposta correta está certa — direta para questões simples, mais desenvolvida apenas se a questão exigir)",
                "justificativa_base_teorica": "(O conceito gramatical envolvido, citado de forma natural — sem forçar terminologia técnica quando não necessário)",
                "analise_incorretas": "(Texto curto explicando por que as outras alternativas estão erradas)"
            }}
            QUESTÃO:
            {texto_questao}
            """
            resultado_json = chamar_gemini(conteudo=[prompt_resumido], max_tentativa=max_tentativa, exige_json=True)
            if resultado_json.startswith("Erro: "): return resultado_json

            try: 
                return json.loads(resultado_json)
            except json.JSONDecodeError as e: 
                print(f"Erro ao decodificar o JSON gerado: {str(e)}. Resposta bruta: {resultado_json}")
                return "Desculpe, ocorreu um erro ao processar a resposta da questão. Por favor, tente novamente mais tarde."
        
        # fluxo para gabaritos padrão ou detalhado 
        # análise e Raciocínio do contexto da questão, sem analisar as alternativas
        prompt_raciocinio = f"""
            Você é um especialista em língua inglesa, com domínio das referências:
            - Essential Grammar in Use (Murphy)
            - Practical English Usage (Swan)
            - Oxford Practice Grammar

            Analise o núcleo gramatical ou lexical da questão abaixo ANTES de julgar as alternativas.

            REGRAS:
            - Utilize a gramática normativa da língua inglesa, sem inventar regras.
            - Identifique o tema central (ex: tempo verbal, vocabulário, compreensão de imagem/texto) e a regra ou critério aplicável.
            - Calibre a profundidade da análise ao nível da questão: se for uma questão básica (ex: concordância verbal simples, vocabulário, interpretação de imagem), o raciocínio deve ser objetivo e direto. Reserve a análise técnica mais aprofundada para questões que realmente envolvam nuance gramatical (ex: diferenças entre tempos verbais próximos, uso de preposições, condicionais).
            - Não force terminologia técnica (ex: "objeto direto elíptico", "regência verbal") em questões que não a exigem.

            QUESTÃO:
            {texto_questao}

            Gere apenas o raciocínio necessário para resolver o problema, na profundidade adequada ao nível da questão.
        """
        raciocinio = chamar_gemini(prompt_raciocinio, max_tentativa)
        if raciocinio.startswith("Erro: "): return raciocinio 

        # recebe as questoes e a resolução anterior. cruza a resolução com as opções e elimina as incorretas, justificando o pq 
        prompt_eliminacao = f"""
            Com base no seguinte raciocínio:
            {raciocinio}

            Resolva a questão abaixo.

            DIRETRIZES:
            1. Indique a alternativa correta e explique o motivo de forma clara e direta, usando terminologia gramatical apenas quando ela agregar à compreensão.
            2. Explique brevemente por que cada alternativa incorreta está errada — sem repetir o raciocínio teórico já dado, só o suficiente para justificar a eliminação.
            3. Priorize objetividade: explicações devem ser proporcionais à complexidade real da questão. Questões simples merecem respostas curtas e diretas; questões complexas merecem mais desenvolvimento.
            4. Evite jargão desnecessário, redundância entre frases, ou linguagem que pareça mais sofisticada do que a questão exige.

            QUESTÃO:
            {texto_questao}
        """
        analise_alternativas = chamar_gemini(prompt_eliminacao, max_tentativa)
        if analise_alternativas.startswith("Erro: "): return analise_alternativas 

        instrucao_nivel = "Corte qualquer trecho redundante, repetitivo ou desproporcionalmente técnico em relação à dificuldade real da questão."
        
        if nivel_explicacao == "detalhado": 
            instrucao_nivel = "Gere uma resolução rica em detalhes. Explique minuciosamente a teoria gramatical e ofereça uma análise profunda para cada alternativa incorreta."

        # estruturação do gabarito (JSON) unindo os dois prompts anteriores
        prompt_json = f"""
            Abaixo está a análise de uma questão de inglês:
            {analise_alternativas}

            Revise o conteúdo e consolide em um JSON didático e CONCISO. Corte qualquer trecho redundante, repetitivo ou desproporcionalmente técnico em relação à dificuldade real da questão.

            DIRETRIZ DE PROFUNDIDADE: {instrucao_nivel}

            Retorne UM ÚNICO OBJETO JSON com as chaves:
            {{
                "alternativa_correta": (Apenas a letra, ex: "A"),
                "resolucao_detalhada": (Explicação clara e objetiva do porquê a resposta correta está certa — direta para questões simples, mais desenvolvida apenas se a questão exigir),
                "justificativa_base_teorica": (O conceito gramatical envolvido, citado de forma natural — sem forçar terminologia técnica quando não necessário),
                "analise_incorretas": (Texto curto explicando por que as outras alternativas estão erradas)
            }}
            Garanta que o JSON seja válido e que a linguagem seja acessível ao nível da questão (evite explicações de nível acadêmico para questões básicas).
        """
        resultado_json = chamar_gemini(
            conteudo=[prompt_json],
            max_tentativa = max_tentativa, 
            exige_json=True
        ) 

        if resultado_json.startswith("Erro: "): return resultado_json

        try: 
            dados_processados = json.loads(resultado_json)
            return dados_processados
        except json.JSONDecodeError as e:
            print(f"Erro ao decodificar o JSON gerado: {str(e)}. Resposta bruta: {resultado_json}")
            return "Desculpe, ocorreu um erro ao processar a resposta da questão. Por favor, tente novamente mais tarde."

    finally: 
        for arquivo in arquivos_gemini: 
            try: 
                config.client.files.delete(name=arquivo.name)
                print(f"Lixeira da Nuvem: Imagem {arquivo.name} removida com sucesso.")
            except Exception as e:
                print(f"Aviso: Não foi possível apagar a imagem {arquivo.name} da nuvem: {e}")

def chamar_gemini(conteudo: list, max_tentativa: int, exige_json: bool = False):
    config_geracao = types.GenerateContentConfig()
    
    if exige_json:
        config_geracao.response_mime_type = "application/json"

    for tentativa in range(max_tentativa): 
        try: 
            response = config.client.models.generate_content(
                model = config.NOME_MODELO, 
                contents=conteudo,
                config=config_geracao
            )

            texto_resposta = response.text.strip()

            if exige_json: 
                if texto_resposta.startswith("```json"): 
                    texto_resposta = texto_resposta[7:-3].strip()
                elif texto_resposta.startswith("```"): 
                    texto_resposta = texto_resposta[3:-3].strip()
            
            return texto_resposta
        
        except Exception as e: 
            erro_str = str(e)

            if "404" in erro_str: 
                print(f"Erro FATAL de configuração (404): O modelo {config.NOME_MODELO} não foi encontrado. Verifique a configuração do nome do modelo e a disponibilidade na sua conta Gemini.")
                return "Erro: Modelo não encontrado (404). Verifique a configuração."
            
            if "429" in erro_str or "RESOURCE_EXHAUSTED" in erro_str: 
                print(f"Erro de limite de taxa (429) ou recurso esgotado. Tentativa {tentativa + 1} de {max_tentativa}. Aguardando para tentar novamente...")
                time.sleep(2 ** tentativa) 
                continue
                
            print(f"Erro ao chamar a API do Gemini: {erro_str}")
            return "Desculpe, ocorreu um erro ao processar sua solicitação. Por favor, tente novamente mais tarde."
        
    return "O sistema está enfrentando um alto volume de solicitações. Por favor, tente novamente mais tarde."
            