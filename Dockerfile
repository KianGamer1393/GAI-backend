# مرحله ۱: بیلد سرویس Go
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY model-service/ .
RUN go mod init gdi-space
RUN go build -o /app/model-service .

# مرحله ۲: ایمیج نهایی با PHP + Apache
FROM php:8.3-apache
RUN apt-get update && apt-get install -y libsqlite3-dev && docker-php-ext-install pdo_sqlite
COPY public/ /var/www/html/
COPY --from=builder /app/model-service /usr/local/bin/model-service

# اجرای همزمان PHP و Go
CMD ["sh", "-c", "model-service & apache2-foreground"]
