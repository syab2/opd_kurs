-- Create admin user placeholder (password to be set on first login via backend if blank)
INSERT INTO users (email, password_hash, role)
VALUES ('admin@library.local', '$2a$10$C9s7J5C0vYw8i2mQzQe2.Oe1m1F1Yp8mH9l6s3RZ2s6R1lCw5YFba', 'admin')
ON CONFLICT (email) DO NOTHING;
-- The hash corresponds to password: admin123

