import sqlite3
import json 

def iniciar_banco():
    conn = sqlite3.connect('historico.db')
    cursor = conn.cursor()

    cursor.execute("""
        CREATE TABLE IF NOT EXISTS provas (
            id INTEGER  PRIMARY KEY AUTOINCREMENT,
            usuario_id TEXT NOT NULL, 
            nome_arquivo TEXT, 
            gabarito_json TEXT, 
            data_criacao DATETIME DEFAULT CURRENT_TIMESTAMP 
        )
    """)
    conn.commit()
    conn.close()

def salvar_prova(usuario_id, nome_arquivo, gabarito_json): 
    conn = sqlite3.connect('historico.db')
    cursor = conn.cursor()

    gabarito_texto = json.dumps(gabarito)
    cursor.execute("""
        INSERT INTO provas (usuario_id, nome_arquivo, gabarito_json)
    """, (usuario_id, nome_arquivo, gabarito_texto))
    conn.commit()
    conn.close()

    
