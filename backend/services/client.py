from API_KEY import GEMINI_API_KEY
from google import genai

#parametros gerais do modelo de IA 
client = None
GEMINI_AVAILABLE = False
NOME_MODELO = 'gemini-3.1-flash-lite'

def inicializar_cliente_gemini(): 
    global client, GEMINI_AVAILABLE 
    if GEMINI_API_KEY:
        try: 
            client = genai.Client(api_key=GEMINI_API_KEY)
            GEMINI_AVAILABLE = True
            print("Cliente do Gemini inicializado com sucesso.")
        except Exception as e:
            print(f"Erro ao inicializar o cliente do Gemini: {str(e)}")
            GEMINI_AVAILABLE = False 