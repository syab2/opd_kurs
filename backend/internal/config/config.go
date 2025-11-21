package config

import (
    "os"
)

type Config struct {
    Port      string
    DBDsn     string
    JWTSecret []byte
    CORSOrigins string
}

func FromEnv() Config {
    port := getenv("PORT", "8080")
    dsn := getenv("DB_DSN", "")
    secret := []byte(getenv("JWT_SECRET", "change_me"))
    cors := getenv("CORS_ORIGINS", "*")
    return Config{Port: port, DBDsn: dsn, JWTSecret: secret, CORSOrigins: cors}
}

func getenv(k, def string) string {
    if v := os.Getenv(k); v != "" { return v }
    return def
}



