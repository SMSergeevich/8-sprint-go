# ---------- Stage 1: сборка ----------
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/app .

# ---------- Stage 2: рантайм ----------
FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/bin/app ./app

CMD ["./app"]