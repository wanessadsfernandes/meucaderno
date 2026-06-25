import os 

class Estado: 
    def __init__(self): 
        self.questoes_detectadas = 0
        self.formato_detectado = None
        self.concluido = False 
    
    def reset(self): 
        self.__init__()