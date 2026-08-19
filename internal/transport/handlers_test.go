package transport

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"example.com/field-notes/internal/service"
)

// 复核"记录不存在"在 HTTP 层必须可被识别为 404，而非被当作 400 普通失败，
// 否则客户端无法据此停止重试。
func newHandler() *Handler {
	svc := service.NewObservationService(
		repository.NewObservationStore(),
		repository.NewSpecimenStore(),
		repository.NewReviewStore(),
		repository.NewEventStore(),
	)
	return NewHandler(svc)
}

func do(t *testing.T, h http.Handler, method, path string, body any) (int, map[string]string) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var payload map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec.Code, payload
}

func TestMissingObservationRoutesAs404(t *testing.T) {
	h := NewRouter(newHandler())

	if code, body := do(t, h, http.MethodGet, "/observations/obs-missing", nil); code != http.StatusNotFound || body["error"] != "not found" {
		t.Fatalf("get missing: code=%d body=%v", code, body)
	}
	if code, _ := do(t, h, http.MethodPost, "/observations/obs-missing/specimens", map[string]any{"container": "tube", "temperature": 4}); code != http.StatusNotFound {
		t.Fatalf("specimen missing: code=%d", code)
	}
	if code, _ := do(t, h, http.MethodPost, "/observations/obs-missing/review", map[string]any{"reviewer": "mei", "decision": "approved"}); code != http.StatusNotFound {
		t.Fatalf("review missing: code=%d", code)
	}
}

// StatusForError 必须穿透 fmt.Errorf("%w") 包装，把 not found 映射为 404。
func TestStatusForErrorUnwrapsSentinel(t *testing.T) {
	wrapped := fmt.Errorf("specimen observation: %w", model.ErrNotFound)
	if got := StatusForError(wrapped); got != http.StatusNotFound {
		t.Fatalf("StatusForError wrapped not found: got %d", got)
	}
	// 直接的 sentinel 也仍需识别
	if got := StatusForError(model.ErrNotFound); got != http.StatusNotFound {
		t.Fatalf("StatusForError bare not found: got %d", got)
	}
	// 非 not-found 错误仍回退 400
	if got := StatusForError(errors.New("invalid input")); got != http.StatusBadRequest {
		t.Fatalf("StatusForError other: got %d", got)
	}
}
