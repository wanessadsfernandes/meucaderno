from flask import Flask 
from flask_socketio import SocketIO

def configurar_servidor(): 
    app = Flask (__name__)
    socketio = SocketIO(app, cors_allowed_origins="*", async_mode="threading")
    return app, socketio

app, socketio = configurar_servidor()