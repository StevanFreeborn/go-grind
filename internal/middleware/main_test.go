package middleware_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevanFreeborn/go-grind/internal/middleware"
)

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer

	loggingMiddleware := middleware.Logging(&buf)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handlerToTest := loggingMiddleware(nextHandler)

	req := httptest.NewRequest("GET", "http://example.com/admin", nil)
	rr := httptest.NewRecorder()
	handlerToTest.ServeHTTP(rr, req)

	output := buf.String()

	if output == "" {
		t.Error("Expected log output, got empty string")
	}

	expectedParts := []string{"GET", "/admin"}

	for _, part := range expectedParts {
		if !strings.Contains(output, part) {
			t.Errorf("Log output '%s' did not contain expected part '%s'", output, part)
		}
	}
}
