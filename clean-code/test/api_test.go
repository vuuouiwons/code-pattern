package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"clean-code/internal/adapter/http/handler"
	"clean-code/internal/adapter/repository"
	"clean-code/internal/infrastructure/database"
	"clean-code/internal/infrastructure/router"
	"clean-code/internal/infrastructure/security"
	"clean-code/internal/usecase"
)

type apiEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Message string `json:"message"`
		Details any    `json:"details"`
	} `json:"error"`
}

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := database.NewConnection("sqlite", dsn)
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	hasher := security.NewBcryptHasher()
	tokenProvider := security.NewJWTProvider("test-super-secret-key-at-least-32-chars", time.Hour)

	userRepo := repository.NewUserRepository(db)
	dataRepo := repository.NewDataRepository(db)

	userUC := usecase.NewUserUseCase(userRepo, hasher, tokenProvider)
	dataUC := usecase.NewDataUseCase(dataRepo)

	authHandler := handler.NewAuthHandler(userUC)
	dataHandler := handler.NewDataHandler(dataUC)

	return router.NewEngine(gin.TestMode, authHandler, dataHandler, tokenProvider)
}

func performRequest(r http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthAndDataCRUDFlow(t *testing.T) {
	r := setupTestRouter(t)

	// 1. Register user -> 201 Created
	w := performRequest(r, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "alice@example.com",
		"password": "strongpassword123",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Ensure password is never leaked in response
	if bytes.Contains(w.Body.Bytes(), []byte("strongpassword123")) || bytes.Contains(w.Body.Bytes(), []byte(`"password"`)) {
		t.Fatalf("password must not appear in register response: %s", w.Body.String())
	}

	// 2. Duplicate email -> 409 Conflict
	w = performRequest(r, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "ALICE@example.com",
		"password": "strongpassword123",
	}, "")
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d: %s", w.Code, w.Body.String())
	}

	// 3. Invalid login -> 401 Unauthorized
	w = performRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "wrongpassword",
	}, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid login, got %d: %s", w.Code, w.Body.String())
	}

	// 4. Valid login -> 200 OK with JWT
	w = performRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "strongpassword123",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid login, got %d: %s", w.Code, w.Body.String())
	}
	var env apiEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	var loginData struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(env.Data, &loginData); err != nil || loginData.Token == "" {
		t.Fatalf("expected non-empty JWT token, got: %s", string(env.Data))
	}
	token := loginData.Token

	// 5. Protected route without token -> 401 Unauthorized
	w = performRequest(r, http.MethodGet, "/api/v1/data", nil, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

	// 6. Protected route with malformed token -> 401 Unauthorized
	w = performRequest(r, http.MethodGet, "/api/v1/data", nil, "not.a.valid.jwt")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with invalid token, got %d", w.Code)
	}

	// 7. Bulk Create with empty slice -> 400 Bad Request
	w = performRequest(r, http.MethodPost, "/api/v1/data", []any{}, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty bulk create, got %d: %s", w.Code, w.Body.String())
	}

	// 8. Bulk Create -> 201 Created
	w = performRequest(r, http.MethodPost, "/api/v1/data", []map[string]string{
		{"data1": "a1", "data2": "a2", "data3": "a3"},
		{"data1": "b1", "data2": "b2", "data3": "b3"},
		{"data1": "c1", "data2": "c2", "data3": "c3"},
	}, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for bulk create, got %d: %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	var created []struct {
		ID    uint   `json:"id"`
		Data1 string `json:"data1"`
		Data2 string `json:"data2"`
		Data3 string `json:"data3"`
	}
	if err := json.Unmarshal(env.Data, &created); err != nil || len(created) != 3 {
		t.Fatalf("expected 3 created records, got %d: %s", len(created), string(env.Data))
	}

	// 9. GetAll -> 200 OK
	w = performRequest(r, http.MethodGet, "/api/v1/data", nil, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for get all, got %d", w.Code)
	}

	// 10. GetByID (existing) -> 200 OK
	w = performRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/data/%d", created[0].ID), nil, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for get by id, got %d", w.Code)
	}

	// 11. GetByID (missing) -> 404 Not Found
	w = performRequest(r, http.MethodGet, "/api/v1/data/99999", nil, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing id, got %d", w.Code)
	}

	// 12. Bulk Update missing required id -> 400 Bad Request
	w = performRequest(r, http.MethodPut, "/api/v1/data", []map[string]any{
		{"data1": "x1", "data2": "x2", "data3": "x3"},
	}, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when id is omitted in bulk update, got %d: %s", w.Code, w.Body.String())
	}

	// 13. Bulk Update atomicity: one valid ID + one non-existent ID -> 404 Not Found & rollback!
	w = performRequest(r, http.MethodPut, "/api/v1/data", []map[string]any{
		{"id": created[0].ID, "data1": "SHOULD_ROLLBACK", "data2": "x2", "data3": "x3"},
		{"id": 99999, "data1": "missing", "data2": "missing", "data3": "missing"},
	}, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for bulk update with non-existent id, got %d: %s", w.Code, w.Body.String())
	}

	// Verify rollback: created[0] must still have data1 == "a1"
	w = performRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/data/%d", created[0].ID), nil, token)
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	var fetched struct {
		Data1 string `json:"data1"`
	}
	_ = json.Unmarshal(env.Data, &fetched)
	if fetched.Data1 != "a1" {
		t.Fatalf("expected transaction rollback keeping data1='a1', got %q", fetched.Data1)
	}

	// 14. Bulk Update (all valid IDs) -> 200 OK
	w = performRequest(r, http.MethodPut, "/api/v1/data", []map[string]any{
		{"id": created[0].ID, "data1": "a1-updated", "data2": "a2-updated", "data3": "a3-updated"},
		{"id": created[1].ID, "data1": "b1-updated", "data2": "b2-updated", "data3": "b3-updated"},
	}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid bulk update, got %d: %s", w.Code, w.Body.String())
	}

	// 15. Bulk Delete (empty ids) -> 400 Bad Request
	w = performRequest(r, http.MethodDelete, "/api/v1/data", map[string]any{"ids": []uint{}}, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty bulk delete, got %d", w.Code)
	}

	// 16. Bulk Delete -> 200 OK with deleted_count == 2
	w = performRequest(r, http.MethodDelete, "/api/v1/data", map[string]any{
		"ids": []uint{created[0].ID, created[1].ID},
	}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for bulk delete, got %d: %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	var delRes struct {
		DeletedCount int64 `json:"deleted_count"`
	}
	_ = json.Unmarshal(env.Data, &delRes)
	if delRes.DeletedCount != 2 {
		t.Fatalf("expected deleted_count=2, got %d", delRes.DeletedCount)
	}
}
