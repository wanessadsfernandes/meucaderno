import os 
from flask import Blueprint, send_from_directory, jsonify 

interface_bp = Blueprint('interface', __name__)

DIRETORIO_ATUAL = os.path.dirname(os.path.abspath(__file__))
FRONTEND_DIR = os.path.join(DIRETORIO_ATUAL, '..', '..', '..', 'frontend')

@interface_bp.route('/')
def index(): 
    '''serve a pagina HTML'''
    return send_from_directory(FRONTEND_DIR, 'interface.html')