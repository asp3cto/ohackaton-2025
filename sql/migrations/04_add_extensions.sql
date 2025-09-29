-- +goose Up
-- Полный миграционный скрипт для системы рекомендаций отелей

-- Проверка версии PostgreSQL (требуется 12+ для некоторых функций)
-- +goose StatementBegin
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
-- +goose StatementEnd

-- Включение расширений для оптимизации
CREATE EXTENSION IF NOT EXISTS btree_gin;
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

-- Создание схемы для системы рекомендаций
CREATE SCHEMA IF NOT EXISTS recommendations;

-- Вывод информации о начале миграции
-- +goose StatementBegin
DO $$
BEGIN
    RAISE NOTICE 'Начинаем создание системы рекомендаций отелей...';
    RAISE NOTICE 'Время начала: %', NOW();
END $$;
-- +goose StatementEnd

-- +goose Down
DROP SCHEMA IF EXISTS recommendations CASCADE;
DROP EXTENSION IF EXISTS pg_stat_statements;
DROP EXTENSION IF EXISTS btree_gin;