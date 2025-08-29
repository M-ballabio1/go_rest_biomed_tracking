# Stage 1: Build
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Installa git e altre dipendenze
RUN apk add --no-cache git

# Copia moduli e scarica dipendenze
COPY go.mod go.sum ./
RUN go mod download

# Copia il codice sorgente
COPY . .

# Compila l'eseguibile
RUN go build -o /bin/server ./cmd/server

# Stage 2: Runtime
FROM alpine:latest

# Certificati per HTTPS
RUN apk --no-cache add ca-certificates

# Copia l'eseguibile dal builder
COPY --from=builder /bin/server /bin/server

# Porta di ascolto (Cloud Run usa 8080 per default)
EXPOSE 8080

# Avvia il server
CMD ["/bin/server"]
