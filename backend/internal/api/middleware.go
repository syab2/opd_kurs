package api

import (
    "context"
    "net/http"
    "strings"

    "github.com/golang-jwt/jwt/v5"
    "github.com/julienschmidt/httprouter"
)

type ctxKey string

const (
    ctxUserID ctxKey = "user_id"
    ctxUserRole ctxKey = "user_role"
)

func (a *API) withAuth(next httprouter.Handle) httprouter.Handle {
    return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
        auth := r.Header.Get("Authorization")
        if !strings.HasPrefix(auth, "Bearer ") {
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return
        }
        tokenStr := strings.TrimPrefix(auth, "Bearer ")
        token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
            return a.JWTSecret, nil
        })
        if err != nil || !token.Valid {
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return
        }
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return
        }
        uid, _ := claims["uid"].(float64)
        role, _ := claims["role"].(string)
        ctx := context.WithValue(r.Context(), ctxUserID, int(uid))
        ctx = context.WithValue(ctx, ctxUserRole, role)
        next(w, r.WithContext(ctx), ps)
    }
}

func requireAdmin(next httprouter.Handle) httprouter.Handle {
    return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
        role, _ := r.Context().Value(ctxUserRole).(string)
        if role != "admin" {
            http.Error(w, "forbidden", http.StatusForbidden)
            return
        }
        next(w, r, ps)
    }
}



