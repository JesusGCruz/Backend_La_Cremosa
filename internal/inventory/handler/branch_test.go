package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/JesusGCruz/internal/inventory/dto"
	"github.com/JesusGCruz/internal/inventory/model"
)

type fakeBranchService struct {
	result model.Branch
	err    error
	calls  int
}

func (f *fakeBranchService) Create(_ context.Context, _ model.Branch) (model.Branch, error) {
	f.calls++
	return f.result, f.err
}

func setupTestRouter(svc *fakeBranchService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewBranch(svc)
	r.POST("/api/v1/inventory/branches", h.Create)
	return r
}

func TestBranchHandler_Create_InvalidJSON(t *testing.T) {
	svc := &fakeBranchService{}
	r := setupTestRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/branches", bytes.NewBufferString(`{"name": 123}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status esperado 400, se obtuvo %d", w.Code)
	}
	if svc.calls != 0 {
		t.Errorf("el service no debió llamarse con JSON inválido (se llamó %d veces)", svc.calls)
	}
}

func TestBranchHandler_Create_ValidationError(t *testing.T) {
	svc := &fakeBranchService{
		err: &model.ValidationError{
			Field:   "zip_code",
			Message: "El código postal debe tener exactamente 5 caracteres numéricos",
		},
	}
	r := setupTestRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/branches", bytes.NewBufferString(`{"zip_code":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status esperado 400, se obtuvo %d", w.Code)
	}

	var body dto.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if body.Success || body.Field != "zip_code" {
		t.Errorf("respuesta inesperada: %+v", body)
	}
}

func TestBranchHandler_Create_InternalError(t *testing.T) {
	svc := &fakeBranchService{
		err: &model.InternalError{
			Message: "Ocurrió un error interno al guardar la sucursal. Intente nuevamente más tarde",
		},
	}
	r := setupTestRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/branches", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status esperado 500, se obtuvo %d", w.Code)
	}
}

func TestBranchHandler_Create_Success(t *testing.T) {
	svc := &fakeBranchService{
		result: model.Branch{
			ID:       "019b04a2-7c10-7b2d-8f41-000000000001",
			Name:     "Sucursal Centro",
			IsActive: true,
		},
	}
	r := setupTestRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/branches", bytes.NewBufferString(`{"name":"Sucursal Centro"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status esperado 201, se obtuvo %d", w.Code)
	}

	var body dto.SuccessResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if !body.Success || body.Message != "Sucursal guardada exitosamente" {
		t.Errorf("respuesta inesperada: %+v", body)
	}
}