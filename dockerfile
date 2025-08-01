# --- Estágio 1: Builder ---
FROM golang:1.22.2 AS builder

WORKDIR /rinhadebackend

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# MUDANÇA AQUI: Construímos o executável com o nome 'main' DENTRO do WORKDIR (/app).
# É mais simples e um padrão mais comum.
RUN CGO_ENABLED=0 GOOS=linux go build -o ./main ./cmd/main.go

# --- Final ---
FROM alpine:latest
WORKDIR /rinhadebackend

COPY --from=builder /rinhadebackend/main .

EXPOSE 8080

CMD ["./main"]