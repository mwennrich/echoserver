package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestFiniteResponsesWithoutFlusher(t *testing.T) {
	e := newServer()
	for _, tc := range []struct{ method, path string }{
		{"GET", "/"}, {"GET", "/hello"}, {"GET", "/headers"},
		{"GET", "/speed?size=8"}, {"POST", "/echo"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("X-Test", "hello")
			rec := httptest.NewRecorder()
			// A middleware may implement only the required ResponseWriter methods.
			e.ServeHTTP(struct{ http.ResponseWriter }{rec}, req)
			if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
				t.Fatalf("got status %d and body %q", rec.Code, rec.Body.String())
			}
		})
	}
}

type streamWriter struct {
	http.ResponseWriter
	writes, flushes int
}

func (w *streamWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes > 2 { // Bound the test even if the handler ignores flush errors.
		return 0, io.ErrClosedPipe
	}
	return w.ResponseWriter.Write(p)
}

func (w *streamWriter) FlushError() error {
	w.flushes++
	if w.flushes == 2 {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func TestStreamWithoutFlusher(t *testing.T) {
	e := newServer()
	var got error
	e.HTTPErrorHandler = func(_ *echo.Context, err error) { got = err }
	w := &streamWriter{ResponseWriter: httptest.NewRecorder()}
	e.ServeHTTP(struct{ http.ResponseWriter }{w}, httptest.NewRequest("GET", "/stream?interval=1ms", nil))
	if !errors.Is(got, http.ErrNotSupported) || w.writes != 1 {
		t.Fatalf("got %d writes, error %v", w.writes, got)
	}
}

func TestStreamStopsOnFlushError(t *testing.T) {
	e := newServer()
	var got error
	e.HTTPErrorHandler = func(_ *echo.Context, err error) { got = err }
	w := &streamWriter{ResponseWriter: httptest.NewRecorder()}
	e.ServeHTTP(w, httptest.NewRequest("GET", "/stream?interval=1ms", nil))
	if !errors.Is(got, io.ErrUnexpectedEOF) || w.writes != 2 || w.flushes != 2 {
		t.Fatalf("got %d writes, %d flushes, error %v", w.writes, w.flushes, got)
	}
}
