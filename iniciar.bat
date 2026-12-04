@echo off
rem Dois cliques para abrir o app. "iniciar.bat -dev" abre o modo desenvolvimento (Vite com recarga).
rem Passos: instala o frontend (so na primeira vez), gera o frontend, compila o Go e roda.
cd /d "%~dp0"
where go >nul 2>nul || (echo Nao achei o Go. Instale em https://go.dev/dl e tente de novo. & goto erro)
where npm >nul 2>nul || (echo Nao achei o npm. Instale o Node.js em https://nodejs.org e tente de novo. & goto erro)
if not exist frontend\node_modules (
  echo Instalando as dependencias do frontend ^(so na primeira vez^)...
  call npm --prefix frontend install || goto erro
)
echo Gerando o frontend...
call npm --prefix frontend run build --silent || goto erro
echo Compilando...
go build -o meu-caderno.exe . || goto erro
.\meu-caderno.exe %*
exit /b
:erro
echo Nao deu para iniciar. Veja a mensagem acima.
pause
