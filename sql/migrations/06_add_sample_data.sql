-- +goose Up
-- Пример данных для тестирования системы рекомендаций

-- Вставка тестовых пользователей
INSERT INTO users (username, email) VALUES
('alice', 'alice@example.com'),
('bob', 'bob@example.com'),
('charlie', 'charlie@example.com'),
('diana', 'diana@example.com'),
('eve', 'eve@example.com'),
('frank', 'frank@example.com'),
('grace', 'grace@example.com'),
('henry', 'henry@example.com');

-- Вставка тестовых отелей
INSERT INTO hotels (name, description, location) VALUES
('Grand Hotel Plaza', 'Роскошный отель в центре города', 'Москва'),
('Seaside Resort', 'Курортный отель на берегу моря', 'Сочи'),
('Mountain Lodge', 'Уютный отель в горах', 'Красная Поляна'),
('Business Hotel', 'Современный отель для деловых поездок', 'Санкт-Петербург'),
('Historic Inn', 'Отель в историческом здании', 'Казань'),
('Airport Hotel', 'Удобный отель рядом с аэропортом', 'Москва'),
('Spa Resort', 'Отель с комплексом спа-услуг', 'Крым'),
('Budget Hostel', 'Экономичный вариант размещения', 'Москва');

-- Создание дружеских связей
-- Alice дружит с Bob, Charlie, Diana
INSERT INTO friendships (user_id, friend_id) VALUES
(1, 2), (2, 1), -- Alice <-> Bob
(1, 3), (3, 1), -- Alice <-> Charlie
(1, 4), (4, 1); -- Alice <-> Diana

-- Bob дружит с Eve, Frank
INSERT INTO friendships (user_id, friend_id) VALUES
(2, 5), (5, 2), -- Bob <-> Eve
(2, 6), (6, 2); -- Bob <-> Frank

-- Charlie дружит с Grace
INSERT INTO friendships (user_id, friend_id) VALUES
(3, 7), (7, 3); -- Charlie <-> Grace

-- Diana дружит с Henry
INSERT INTO friendships (user_id, friend_id) VALUES
(4, 8), (8, 4); -- Diana <-> Henry

-- Eve дружит с Grace
INSERT INTO friendships (user_id, friend_id) VALUES
(5, 7), (7, 5); -- Eve <-> Grace

-- Вставка оценок отелей
-- Alice оценила отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(1, 1, 4, 'Отличный отель, прекрасный сервис'),
(1, 2, 3, 'Неплохо, но далеко от центра'),
(1, 3, 4, 'Красивые виды, уютная атмосфера');

-- Bob оценил отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(2, 1, 4, 'Хороший отель для бизнес-поездок'),
(2, 4, 4, 'Удобное расположение'),
(2, 5, 3, 'Старомодно, но уютно'),
(2, 6, 4, 'Очень удобно для ранних рейсов');

-- Charlie оценил отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(3, 2, 4, 'Потрясающий вид на море'),
(3, 3, 4, 'Отличное место для отдыха'),
(3, 7, 4, 'Прекрасный спа-комплекс');

-- Diana оценила отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(4, 1, 3, 'Дорого, но качественно'),
(4, 8, 2, 'Бюджетно, но не очень комфортно'),
(4, 4, 4, 'Стандартный бизнес-отель');

-- Eve оценила отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(5, 2, 4, 'Лучший курортный отель'),
(5, 3, 4, 'Хорошо для активного отдыха'),
(5, 7, 4, 'Незабываемый спа-отдых');

-- Frank оценил отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(6, 1, 4, 'Солидный отель'),
(6, 4, 3, 'Удобно для работы'),
(6, 6, 4, 'Практичный выбор');

-- Grace оценила отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(7, 2, 4, 'Романтичное место'),
(7, 3, 4, 'Отличные горные виды'),
(7, 7, 4, 'Идеально для релакса');

-- Henry оценил отели
INSERT INTO ratings (user_id, hotel_id, rating, review_text) VALUES
(8, 1, 3, 'Нормальный отель'),
(8, 5, 4, 'Интересная архитектура'),
(8, 8, 1, 'Дешево и сердито');

-- +goose Down
DELETE FROM ratings;
DELETE FROM friendships;
DELETE FROM hotels;
DELETE FROM users;
