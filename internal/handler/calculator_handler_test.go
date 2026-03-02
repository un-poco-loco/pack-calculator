package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"re-partners/internal/model"
	"re-partners/internal/service"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockCalculatorService struct {
	result *model.CalculationResult
	err    error
}

func (m *mockCalculatorService) Calculate(_ int, _ []int) (*model.CalculationResult, error) {
	return m.result, m.err
}

func newTestRouter(svc calculatorService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/calculate", NewCalculatorHandler(svc).Calculate)
	return r
}

func TestCalculatorHandler_NoPackSizes(t *testing.T) {
	router := newTestRouter(&mockCalculatorService{err: service.ErrNoPackSizes})

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(`{"orderAmount": 251}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["errorCode"] != "NO_PACK_SIZES" {
		t.Errorf("expected errorCode NO_PACK_SIZES, got %v", resp["errorCode"])
	}
}

func TestCalculatorHandler_Success(t *testing.T) {
	mock := &mockCalculatorService{result: &model.CalculationResult{
		OrderAmount: 251,
		TotalItems:  500,
		TotalPacks:  1,
		Packs:       map[int]int{500: 1},
	}}
	router := newTestRouter(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(`{"orderAmount": 251}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestCalculatorHandler_InvalidRequest(t *testing.T) {
	router := newTestRouter(&mockCalculatorService{})

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
