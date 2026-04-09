FROM golang:1.24.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o server ./cmd/server/main.go

FROM scratch

WORKDIR /app

COPY --from=builder /app/server .

COPY --from=builder /app/.env .

EXPOSE 8080

CMD ["./server"]