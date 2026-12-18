-- +goose Up
ALTER TABLE personal.profiles ADD COLUMN display_name VARCHAR(60);

INSERT INTO personal.interests (slug, name, category) VALUES
    ('coffee', 'Кофе', 'food'),
    ('board-games', 'Настолки', 'leisure'),
    ('walks', 'Прогулки', 'outdoors'),
    ('sports', 'Спорт', 'outdoors'),
    ('music', 'Музыка', 'culture'),
    ('cinema', 'Кино', 'culture'),
    ('books', 'Книги', 'culture'),
    ('exhibitions', 'Выставки', 'culture')
ON CONFLICT DO NOTHING;

-- +goose Down
-- Keep shared catalog entries and user selections when rolling back the column.
ALTER TABLE personal.profiles DROP COLUMN display_name;
