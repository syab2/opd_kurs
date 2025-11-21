package db

import (
    "context"

    "github.com/jackc/pgx/v5/pgxpool"
    "golang.org/x/crypto/bcrypt"
)

func EnsureAdmin(pool *pgxpool.Pool, email, password string) error {
    if email == "" || password == "" {
        return nil
    }
    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    // Upsert admin: create if missing, otherwise update password and ensure role
    _, err := pool.Exec(context.Background(), `
        INSERT INTO users(email, password_hash, role)
        VALUES ($1, $2, 'admin')
        ON CONFLICT (email)
        DO UPDATE SET password_hash = EXCLUDED.password_hash, role = 'admin'
    `, email, string(hash))
    return err
}

