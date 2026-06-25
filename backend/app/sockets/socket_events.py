from flask import request
from flask_socketio import emit
from app.server import socketio

def register_socket_events(socketio): 
    # evento acionado quando o frontend se conecta com o backend 
    @socketio.on('connect')
    def handle_connect(): 
        print("Novo cliente conectado ao WebSocket!")
    
    @socketio.on('disconnect')
    def handle_disconnect(): 
        print("Cliente desconectado.")