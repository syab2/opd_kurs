-- Seed some example books
INSERT INTO books (title, author, description, available_count)
VALUES
('Clean Code', 'Robert C. Martin', 'A Handbook of Agile Software Craftsmanship', 3),
('The Pragmatic Programmer', 'Andrew Hunt, David Thomas', 'Journey to Mastery', 2),
('Design Patterns', 'Erich Gamma et al.', 'Elements of Reusable Object-Oriented Software', 1)
ON CONFLICT DO NOTHING;



