# 1. Frontend: gera frontend/dist.
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2. Backend: compila o executável com o frontend embutido.
FROM golang:1.27-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY backend/ ./backend/
COPY --from=frontend /app/frontend/dist ./frontend/dist
# timetzdata: o fuso (TZ) funciona mesmo sem tzdata na imagem final.
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /meu-caderno . \
    && mkdir /data

# 3. Imagem final: só o executável e os certificados para falar com a API da Anthropic.
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=backend /meu-caderno /app/meu-caderno
COPY --from=backend /data /data
ENV HOST=0.0.0.0 \
    PORTA=8000 \
    BANCO=/data/estudos.db \
    TZ=America/Sao_Paulo
VOLUME /data
EXPOSE 8000
ENTRYPOINT ["/app/meu-caderno", "-sem-navegador"]
