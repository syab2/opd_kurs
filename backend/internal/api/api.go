package api

import (
    "encoding/json"
    "net/http"
    "os"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/julienschmidt/httprouter"
)

type API struct {
    DB        *pgxpool.Pool
    JWTSecret []byte
}

func New(db *pgxpool.Pool, jwtSecret []byte) *API {
    return &API{DB: db, JWTSecret: jwtSecret}
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    type resp struct {
        Status string `json:"status"`
        Env    string `json:"env"`
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(resp{Status: "ok", Env: os.Getenv("ENV")})
}

