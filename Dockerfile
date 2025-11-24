# build
FROM golang:1.24-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0 \
    GOOS=linux 

COPY go.mod go.sum ./

RUN go mod download

COPY . ./

RUN go build -o server_agnos ./

# run
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app ./  
COPY .env ./

EXPOSE 8080

CMD ["./server_agnos"]