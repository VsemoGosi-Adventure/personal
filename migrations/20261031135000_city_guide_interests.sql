-- +goose Up
INSERT INTO personal.interests (slug, name, category) VALUES
    ('theatre', 'Театр', 'culture'),
    ('stand-up', 'Стендап', 'leisure'),
    ('workshops', 'Мастер-классы', 'leisure'),
    ('lectures', 'Лекции', 'culture'),
    ('quizzes', 'Квизы', 'leisure'),
    ('parties', 'Вечеринки', 'leisure')
ON CONFLICT DO NOTHING;

-- +goose Down
-- Keep shared catalog entries and user selections on rollback.
SELECT 1;
