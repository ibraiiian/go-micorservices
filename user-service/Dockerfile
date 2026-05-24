# Gunakan image Go resmi
FROM golang:1.23-alpine

# Set folder kerja di dalam container
WORKDIR /app

# Copy file go.mod dan go.sum (jika ada), lalu download dependensi
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh kode
COPY . .

# Compile aplikasinya menjadi file bernama 'main'
RUN go build -o main .

# Ekspos port 8001
EXPOSE 8001

# Jalankan aplikasinya
CMD ["./main"]