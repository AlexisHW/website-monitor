FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Без CGO!
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./backend

FROM alpine:latest

WORKDIR /root/

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /app/main .
COPY --from=builder /app/frontend ./frontend

RUN mkdir -p /data

EXPOSE 8080

CMD ["./main"]