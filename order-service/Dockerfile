FROM golang:1.25-alpine
WORKDIR /app

COPY pb/go.mod ./pb/go.mod
COPY order-service/go.mod order-service/go.sum ./order-service/

WORKDIR /app/order-service
RUN go mod download

COPY pb/*.go ../pb/
COPY order-service/. ./
RUN go build -o main .

# Ekspos port 8002
EXPOSE 8002

CMD ["./main"]
