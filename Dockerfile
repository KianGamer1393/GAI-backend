# مرحله ۱: بیلد سرویس Go
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY model-service/ .
RUN go mod init gdi-space && go build -o /app/model-service .

# مرحله ۲: PHP + Apache روی پورت 8080
FROM php:8.3-apache

RUN sed -ri -e 's/Listen 80/Listen 8080/g' /etc/apache2/ports.conf && \
    sed -ri -e 's/:80>/:8080>/g' /etc/apache2/sites-available/000-default.conf

COPY public/ /var/www/html/
COPY --from=builder /app/model-service /usr/local/bin/model-service

EXPOSE 8080
CMD ["sh", "-c", "model-service & apache2-foreground"]
