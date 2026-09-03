package bunrouter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMethodNotAllowedParamInMiddle(t *testing.T) {
	handler := func(w http.ResponseWriter, req Request) error { return nil }

	router := New()
	router.GET("/api/v1/jobs/:name/:id", handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/jobs/box/job1", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusMethodNotAllowed, w.Code)

	var called int
	router = New(WithMethodNotAllowedHandler(func(w http.ResponseWriter, req Request) error {
		called++
		w.WriteHeader(http.StatusMethodNotAllowed)
		return nil
	}))
	router.GET("/api/v1/jobs/:name/:id", handler)

	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
	require.Equal(t, 1, called)
}
