-- Полный миграционный скрипт для системы рекомендаций отелей
-- Запускать в порядке: 01 -> 02 -> 03

-- Проверка версии PostgreSQL (требуется 12+ для некоторых функций)
DO $$
BEGIN
    IF version() NOT LIKE '%PostgreSQL 12%' AND 
       version() NOT LIKE '%PostgreSQL 13%' AND 
       version() NOT LIKE '%PostgreSQL 14%' AND 
       version() NOT LIKE '%PostgreSQL 15%' AND 
       version() NOT LIKE '%PostgreSQL 16%' THEN
        RAISE WARNING 'Рекомендуется использовать PostgreSQL 12+ для оптимальной производительности';
    END IF;
END $$;

-- Создание базы данных (раскомментировать при необходимости)
-- CREATE DATABASE hotel_recommendations;

-- Подключение к базе данных (раскомментировать при необходимости)
-- \c hotel_recommendations;

-- Включение расширений для оптимизации
CREATE EXTENSION IF NOT EXISTS btree_gin;
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

-- Создание схемы для системы рекомендаций
CREATE SCHEMA IF NOT EXISTS recommendations;

-- Установка search_path для использования схемы
SET search_path TO recommendations, public;

-- Вывод информации о начале миграции
DO $$
BEGIN
    RAISE NOTICE 'Начинаем создание системы рекомендаций отелей...';
    RAISE NOTICE 'Время начала: %', NOW();
END $$;
