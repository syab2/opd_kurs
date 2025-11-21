package api

import (
    "context"
    "encoding/json"
    "net/http"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/jackc/pgx/v5"
    "github.com/julienschmidt/httprouter"
    "golang.org/x/crypto/bcrypt"
)

func (a *API) RegisterRoutes(r *httprouter.Router) {
    r.GET("/api/v1/health", a.handleHealth)

    r.POST("/api/v1/auth/register", a.handleRegister)
    r.POST("/api/v1/auth/login", a.handleLogin)
    r.GET("/api/v1/me", a.withAuth(a.handleMe))

    r.GET("/api/v1/books", a.handleBooksList)
    r.GET("/api/v1/books/:id", a.handleBookGet)
    r.POST("/api/v1/books", a.withAuth(requireAdmin(a.handleBooksCreate)))
    r.DELETE("/api/v1/books/:id", a.withAuth(requireAdmin(a.handleBooksDelete)))

    r.POST("/api/v1/reservations", a.withAuth(a.handleReserveCreate))
    r.GET("/api/v1/reservations", a.withAuth(a.handleReserveListSelf))
    r.POST("/api/v1/reservations/:id/return", a.withAuth(a.handleReserveReturn))
}

type credentials struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func (a *API) handleRegister(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    var c credentials
    if err := json.NewDecoder(r.Body).Decode(&c); err != nil { http.Error(w, "bad request", http.StatusBadRequest); return }
    if c.Email == "" || c.Password == "" { http.Error(w, "bad request", http.StatusBadRequest); return }
    hash, _ := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
    _, err := a.DB.Exec(context.Background(), "INSERT INTO users(email, password_hash, role) VALUES ($1,$2,'user') ON CONFLICT(email) DO NOTHING", c.Email, string(hash))
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    w.WriteHeader(http.StatusCreated)
}

func (a *API) handleLogin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    var c credentials
    if err := json.NewDecoder(r.Body).Decode(&c); err != nil { http.Error(w, "bad request", http.StatusBadRequest); return }
    var id int
    var hash string
    var role string
    err := a.DB.QueryRow(context.Background(), "SELECT id, password_hash, role FROM users WHERE email=$1", c.Email).Scan(&id, &hash, &role)
    if err != nil { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
    if bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.Password)) != nil { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "uid": id,
        "role": role,
        "exp": time.Now().Add(24 * time.Hour).Unix(),
    })
    s, _ := token.SignedString(a.JWTSecret)
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]string{"token": s})
}

func (a *API) handleBooksList(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    rows, err := a.DB.Query(context.Background(), "SELECT id, title, author, description, available_count FROM books ORDER BY id DESC")
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    defer rows.Close()
    var out []map[string]interface{}
    for rows.Next() {
        var id, available int
        var title, author, description string
        if err := rows.Scan(&id, &title, &author, &description, &available); err != nil { continue }
        out = append(out, map[string]interface{}{"id": id, "title": title, "author": author, "description": description, "available_count": available})
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(out)
}

func (a *API) handleBookGet(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    id := ps.ByName("id")
    var title, author, description string
    var available int
    err := a.DB.QueryRow(context.Background(), "SELECT title, author, description, available_count FROM books WHERE id=$1", id).Scan(&title, &author, &description, &available)
    if err != nil {
        if err == pgx.ErrNoRows { http.Error(w, "not found", http.StatusNotFound); return }
        http.Error(w, "server error", http.StatusInternalServerError); return
    }
    // earliest due date for active reservations
    var nextDue *time.Time
    _ = a.DB.QueryRow(context.Background(), "SELECT MIN(due_at) FROM reservations WHERE book_id=$1 AND returned_at IS NULL", id).Scan(&nextDue)
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]interface{}{
        "id": id,
        "title": title,
        "author": author,
        "description": description,
        "available_count": available,
        "next_due_at": nextDue,
    })
}

func (a *API) handleBooksCreate(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    var b struct { Title, Author, Description string; AvailableCount int `json:"available_count"` }
    if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "bad request", http.StatusBadRequest); return }
    _, err := a.DB.Exec(context.Background(), "INSERT INTO books(title, author, description, available_count) VALUES ($1,$2,$3,$4)", b.Title, b.Author, b.Description, b.AvailableCount)
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    w.WriteHeader(http.StatusCreated)
}

func (a *API) handleBooksDelete(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    id := ps.ByName("id")
    _, err := a.DB.Exec(context.Background(), "DELETE FROM books WHERE id=$1", id)
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleReserveCreate(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    var body struct { BookID int `json:"book_id"`; DueAt time.Time `json:"due_at"` }
    if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, "bad request", http.StatusBadRequest); return }
    uid, _ := r.Context().Value(ctxUserID).(int)
    tx, err := a.DB.Begin(context.Background())
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    defer tx.Rollback(context.Background())
    var available int
    if err := tx.QueryRow(context.Background(), "SELECT available_count FROM books WHERE id=$1 FOR UPDATE", body.BookID).Scan(&available); err != nil { http.Error(w, "not found", http.StatusNotFound); return }
    if available < 1 { http.Error(w, "no copies", http.StatusConflict); return }
    if _, err := tx.Exec(context.Background(), "UPDATE books SET available_count=available_count-1 WHERE id=$1", body.BookID); err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    if _, err := tx.Exec(context.Background(), "INSERT INTO reservations(user_id, book_id, due_at) VALUES ($1,$2,$3)", uid, body.BookID, body.DueAt); err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    if err := tx.Commit(context.Background()); err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    w.WriteHeader(http.StatusCreated)
}

func (a *API) handleReserveListSelf(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    uid, _ := r.Context().Value(ctxUserID).(int)
    rows, err := a.DB.Query(context.Background(), `
        SELECT r.id, r.book_id, b.title, r.reserved_at, r.due_at, r.returned_at
        FROM reservations r
        JOIN books b ON b.id = r.book_id
        WHERE r.user_id = $1
        ORDER BY r.id DESC` , uid)
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    defer rows.Close()
    var out []map[string]interface{}
    for rows.Next() {
        var id, bookID int; var title string; var reservedAt, dueAt time.Time; var returnedAt *time.Time
        if err := rows.Scan(&id, &bookID, &title, &reservedAt, &dueAt, &returnedAt); err == nil {
            out = append(out, map[string]interface{}{"id": id, "book_id": bookID, "title": title, "reserved_at": reservedAt, "due_at": dueAt, "returned_at": returnedAt})
        }
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(out)
}

func (a *API) handleReserveReturn(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    uid, _ := r.Context().Value(ctxUserID).(int)
    id := ps.ByName("id")
    tx, err := a.DB.Begin(context.Background())
    if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    defer tx.Rollback(context.Background())
    var bookID int
    err = tx.QueryRow(context.Background(), "UPDATE reservations SET returned_at=NOW() WHERE id=$1 AND user_id=$2 AND returned_at IS NULL RETURNING book_id", id, uid).Scan(&bookID)
    if err != nil {
        if err == pgx.ErrNoRows { http.Error(w, "not found", http.StatusNotFound); return }
        http.Error(w, "server error", http.StatusInternalServerError); return
    }
    if _, err := tx.Exec(context.Background(), "UPDATE books SET available_count=available_count+1 WHERE id=$1", bookID); err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    if err := tx.Commit(context.Background()); err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
    w.WriteHeader(http.StatusOK)
}

func (a *API) handleMe(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    uid, _ := r.Context().Value(ctxUserID).(int)
    role, _ := r.Context().Value(ctxUserRole).(string)
    var email string
    _ = a.DB.QueryRow(context.Background(), "SELECT email FROM users WHERE id=$1", uid).Scan(&email)
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]interface{}{"id": uid, "email": email, "role": role})
}

