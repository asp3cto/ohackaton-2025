FROM alpine:latest

# Установка необходимых пакетов
RUN apk add --no-cache \
    bash \
    curl \
    wget \
    ca-certificates

# Создание директории для скриптов
WORKDIR /scripts

# Копирование скрипта загрузки
COPY upload-images.sh /scripts/
RUN chmod +x /scripts/upload-images.sh

# Создание директории для изображений
RUN mkdir -p /images

# Команда по умолчанию
CMD ["/scripts/upload-images.sh"]
