package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

/*
GET / → 200 OK, 본문에 "issue_house server is running" 포함
GET /projects → 200 OK, 본문에 "list of projects" 포함
POST /projects → 201 Created, 본문에 "project created" 포함
GET /projects/42 → 200 OK, 본문에 "project detail: 42" 포함
DELETE /projects → 405 Method Not Allowed
GET /not-exist → 404 Not Found
*/

func TestNewHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(logger)

	tests := []struct {
		name           string
		method         string
		path           string
		wantStatus     int
		wantBodySubstr string
	}{
		{
			name:           "루트 경로 정상 응답",
			method:         http.MethodGet,
			path:           "/",
			wantStatus:     http.StatusOK,
			wantBodySubstr: "issue_house server is running",
		},
		{
			name:           "projects 목록 정상 응답",
			method:         http.MethodGet,
			path:           "/projects",
			wantStatus:     http.StatusOK,
			wantBodySubstr: "list of projects",
		},
		{
			name:           "projects 신규 생성 정상 응답",
			method:         http.MethodPost,
			path:           "/projects",
			wantStatus:     http.StatusCreated,
			wantBodySubstr: "project created",
		},
		{
			name:           "project 상세확인 정상 응답",
			method:         http.MethodGet,
			path:           "/projects/42",
			wantStatus:     http.StatusOK,
			wantBodySubstr: "project detail: 42",
		},
		{
			name:       "지원하지 않는 HTTP Method 요청",
			method:     http.MethodDelete,
			path:       "/projects",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "존재하지 않는 경로 요청",
			method:     http.MethodGet,
			path:       "/non-exist",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "healthz 확인",
			method:     http.MethodGet,
			path:       "/healthz",
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantBodySubstr != "" && !strings.Contains(rec.Body.String(), tc.wantBodySubstr) {
				t.Errorf("body = %q, want substring %q", rec.Body.String(), tc.wantBodySubstr)
			}
			if rec.Header().Get("X-Request-ID") == "" {
				t.Error("expected X-Request-ID header to be set, got empty")
			}
		})
	}
}
