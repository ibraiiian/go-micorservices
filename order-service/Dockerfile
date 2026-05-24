FROM golang:1.23-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

# Ekspos port 8002
EXPOSE 8002

CMD ["./main"]