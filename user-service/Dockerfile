# Gunakan image Go resmi
FROM golang:1.25-alpine

# Set folder kerja di dalam container
WORKDIR /app

# Copy file go.mod dan go.sum (jika ada), lalu download dependensi
COPY pb/go.mod ./pb/go.mod
COPY user-service/go.mod user-service/go.sum ./user-service/

WORKDIR /app/user-service
RUN go mod download

# Copy seluruh kode
COPY pb/*.go ../pb/
COPY user-service/. ./

# Compile aplikasinya menjadi file bernama 'main'
RUN go build -o main .

# Ekspos port 8001
EXPOSE 8001

# Jalankan aplikasinya
CMD ["./main"]
