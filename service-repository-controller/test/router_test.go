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

	"service-repository-controller/internal/config"
	"service-repository-controller/internal/controller"
	"service-repository-controller/internal/database"
	"service-repository-controller/internal/dto"
	"service-repository-controller/internal/repository"
	"service-repository-controller/internal/router"
	"service-repository-controller/internal/service"
)

type apiEnvelope[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Error   *struct {
		Code    string      `json:"code"`
		Message string      `json:"message"`
		Details interface{} `json:"details"`
	} `json:"error"`
}

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		DBDriver:      "sqlite",
		DBDSN:         fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name()),
		JWTSecret:     "test-secret-key-at-least-32-bytes-long",
		JWTExpiration: time.Hour,
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("failed to connect test db: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("failed to migrate test db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	dataRepo := repository.NewDataRepository(db)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiration)
	dataSvc := service.NewDataService(dataRepo)

	authCtrl := controller.NewAuthController(authSvc)
	dataCtrl := controller.NewDataController(dataSvc)

	return router.Setup(authCtrl, dataCtrl, authSvc)
}

func performRequest(r http.Handler, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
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

	// 1. Register: invalid payload -> 400
	w := performRequest(r, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "not-an-email",
		"password": "123",
	}, "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid register payload, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Register: valid -> 201
	w = performRequest(r, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "alice@example.com",
		"password": "securepassword123",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid register, got %d: %s", w.Code, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte("securepassword123")) {
		t.Fatalf("password must never appear in register response")
	}

	// 3. Register: duplicate email -> 409
	w = performRequest(r, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "ALICE@example.com",
		"password": "securepassword123",
	}, "")
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d: %s", w.Code, w.Body.String())
	}

	// 4. Login: wrong password -> 401
	w = performRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "wrongpassword",
	}, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d: %s", w.Code, w.Body.String())
	}

	// 5. Login: valid -> 200 + JWT
	w = performRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "securepassword123",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid login, got %d: %s", w.Code, w.Body.String())
	}
	var loginEnv apiEnvelope[dto.LoginResponse]
	if err := json.Unmarshal(w.Body.Bytes(), &loginEnv); err != nil {
		t.Fatalf("failed to parse login response: %v", err)
	}
	token := loginEnv.Data.AccessToken
	if token == "" {
		t.Fatalf("expected non-empty access token")
	}

	// 6. Protected route without token -> 401
	w = performRequest(r, http.MethodGet, "/api/v1/data", nil, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

	// 7. Protected route with invalid token -> 401
	w = performRequest(r, http.MethodGet, "/api/v1/data", nil, "invalid.jwt.token")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with invalid token, got %d", w.Code)
	}

	// 8. Bulk Create: empty slice -> 400
	w = performRequest(r, http.MethodPost, "/api/v1/data", []dto.CreateDataRequest{}, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty bulk create, got %d: %s", w.Code, w.Body.String())
	}

	// 9. Bulk Create: valid -> 201
	w = performRequest(r, http.MethodPost, "/api/v1/data", []dto.CreateDataRequest{
		{Data1: "a1", Data2: "a2", Data3: "a3"},
		{Data1: "b1", Data2: "b2", Data3: "b3"},
		{Data1: "c1", Data2: "c2", Data3: "c3"},
	}, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for bulk create, got %d: %s", w.Code, w.Body.String())
	}
	var createdEnv apiEnvelope[[]dto.DataResponse]
	if err := json.Unmarshal(w.Body.Bytes(), &createdEnv); err != nil {
		t.Fatalf("failed to parse created records: %v", err)
	}
	if len(createdEnv.Data) != 3 {
		t.Fatalf("expected 3 created records, got %d", len(createdEnv.Data))
	}

	// 10. GetAll -> 200
	w = performRequest(r, http.MethodGet, "/api/v1/data", nil, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for get all, got %d", w.Code)
	}

	// 11. GetByID: existing -> 200, missing -> 404, invalid -> 400
	w = performRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/data/%d", createdEnv.Data[0].ID), nil, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for get by id, got %d", w.Code)
	}
	w = performRequest(r, http.MethodGet, "/api/v1/data/9999", nil, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing id, got %d", w.Code)
	}
	w = performRequest(r, http.MethodGet, "/api/v1/data/abc", nil, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-numeric id, got %d", w.Code)
	}

	// 12. Bulk Update: atomic rollback when one ID is missing -> 404 and no partial update
	w = performRequest(r, http.MethodPut, "/api/v1/data", []dto.UpdateDataRequest{
		{ID: createdEnv.Data[0].ID, Data1: "SHOULD_ROLLBACK", Data2: "x", Data3: "y"},
		{ID: 99999, Data1: "missing", Data2: "x", Data3: "y"},
	}, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for bulk update with missing id, got %d: %s", w.Code, w.Body.String())
	}

	// Verify record 0 was NOT modified due to rollback
	w = performRequest(r, http.MethodGet, fmt.Sprintf("/api/v1/data/%d", createdEnv.Data[0].ID), nil, token)
	var checkEnv apiEnvelope[dto.DataResponse]
	_ = json.Unmarshal(w.Body.Bytes(), &checkEnv)
	if checkEnv.Data.Data1 != "a1" {
		t.Fatalf("expected record 0 Data1 to remain 'a1' after rollback, got %q", checkEnv.Data.Data1)
	}

	// 13. Bulk Update: valid -> 200
	w = performRequest(r, http.MethodPut, "/api/v1/data", []dto.UpdateDataRequest{
		{ID: createdEnv.Data[0].ID, Data1: "a1-updated", Data2: "a2-updated", Data3: "a3-updated"},
		{ID: createdEnv.Data[1].ID, Data1: "b1-updated", Data2: "", Data3: "b3-updated"},
	}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid bulk update, got %d: %s", w.Code, w.Body.String())
	}

	// 14. Bulk Delete: valid -> 200 with deleted_count == 2
	w = performRequest(r, http.MethodDelete, "/api/v1/data", dto.BulkDeleteDataRequest{
		IDs: []uint{createdEnv.Data[0].ID, createdEnv.Data[1].ID, 99999},
	}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for bulk delete, got %d: %s", w.Code, w.Body.String())
	}
	var delEnv apiEnvelope[dto.BulkDeleteDataResponse]
	if err := json.Unmarshal(w.Body.Bytes(), &delEnv); err != nil {
		t.Fatalf("failed to parse delete response: %v", err)
	}
	if delEnv.Data.DeletedCount != 2 {
		t.Fatalf("expected deleted_count=2, got %d", delEnv.Data.DeletedCount)
	}
}
