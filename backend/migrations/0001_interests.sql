CREATE TABLE interests (
    id text PRIMARY KEY,
    name text NOT NULL UNIQUE
);
INSERT INTO interests(id, name) VALUES
('development', 'Development'), ('design', 'Design'), ('music', 'Music'),
('gaming', 'Gaming'), ('photography', 'Photography'), ('sports', 'Sports'),
('books', 'Books'), ('food', 'Food'), ('travel', 'Travel'), ('film', 'Film');
