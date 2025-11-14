# Dockerfile

# Base image Go
FROM golang:1.25-alpine

# Set working directory di dalam kontainer
WORKDIR /app

# Air untuk hot-reloading
RUN go install github.com/air-verse/air@latest

# Salin file 'go.mod' dan 'go.sum' terlebih dahulu
COPY go.mod go.sum ./
RUN go mod download

# Salin sisa source code
COPY . .

# Expose port yang definisikan di .env
EXPOSE 8080

# Perintah default untuk menjalankan 'air'
CMD ["air"]