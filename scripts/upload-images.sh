#!/bin/bash

# Скрипт для загрузки изображений из assets/img/ в MinIO бакет
set -e

# Переменные окружения
MINIO_ENDPOINT=${MINIO_ENDPOINT:-"minio:9000"}
MINIO_ACCESS_KEY=${MINIO_ROOT_USER}
MINIO_SECRET_KEY=${MINIO_ROOT_PASSWORD}
BUCKET_NAME=${MINIO_BUCKET:-"hotel-images"}
IMAGES_DIR="/images"

# Для Docker сети используем имя сервиса вместо localhost
if [[ "$MINIO_ENDPOINT" == *"localhost"* ]]; then
    MINIO_ENDPOINT="minio:9000"
fi

echo "Начинаем загрузку изображений в MinIO..."
echo "Endpoint: $MINIO_ENDPOINT"
echo "Bucket: $BUCKET_NAME"
echo "Images directory: $IMAGES_DIR"

# Установка mc (MinIO Client) если не установлен
if ! command -v mc &> /dev/null; then
    echo "Устанавливаем MinIO Client..."
    wget -q https://dl.min.io/client/mc/release/linux-amd64/mc -O /usr/local/bin/mc
    chmod +x /usr/local/bin/mc
fi

# Настройка MinIO alias
echo "Настраиваем подключение к MinIO..."
mc alias set minio http://$MINIO_ENDPOINT $MINIO_ACCESS_KEY $MINIO_SECRET_KEY

# Создание бакета если не существует
echo "Создаем бакет $BUCKET_NAME если не существует..."
mc mb minio/$BUCKET_NAME --ignore-existing

# Загрузка всех изображений из папки
echo "Загружаем изображения..."
if [ -d "$IMAGES_DIR" ]; then
    for image_file in "$IMAGES_DIR"/*.{jpg,jpeg,png,gif,webp}; do
        if [ -f "$image_file" ]; then
            filename=$(basename "$image_file")
            echo "Загружаем: $filename"
            mc cp "$image_file" "minio/$BUCKET_NAME/$filename"
        fi
    done
    echo "Загрузка завершена успешно!"
else
    echo "Папка $IMAGES_DIR не найдена!"
    exit 1
fi

# Показываем список загруженных файлов
echo "Список файлов в бакете:"
mc ls minio/$BUCKET_NAME

echo "Автозагрузка изображений завершена!"
