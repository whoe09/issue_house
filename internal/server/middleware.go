package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

/*
	middleware 구조
	func someMiddleware(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r * http.Request) {
		// 핸들러 실행 전 로직
		next.ServeHttp(w,r)	// 다음 미들웨어 또는 실제 핸들러 시행
		// 핸들러 실행 후 로직
		})
	}
*/

// context 키 충돌을 방지위한 비공개 커스텀 타입
type ctxKey string

const requestIdKey ctxKey = "request_id"

// context에서 requestID 꺼내는 헬퍼 함수
func getRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIdKey).(string); ok {
		return id
	}
	return "unknown"
}

// 1. 요청마다 고유 ID 생성 -> 헤더+Context 주입하는 미들웨어
// 동시에 n개의 요청이 들어올때, 특정 요청 1건에서 발생한 모든 로그를 하나의 ID로 묶어 추척하기 위함
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		reqID := hex.EncodeToString(b)

		w.Header().Set("X-Request-ID", reqID)
		ctx := context.WithValue(r.Context(), requestIdKey, reqID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// 2. 핸들러 내부 panic 잡아 서버 중단+정보 노출 차단
// 핸들러 실행중 오류가 터졌을때
func recoverMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// defer -> 함수가 끝나기 직전 무조건 실행됨
		defer func() {
			if err := recover(); err != nil {
				reqID := getRequestID(r.Context())
				logger.Error("[PANIC] request_id=%s err=%v", reqID, err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ResponseWriter를 감싸 상태 코드를 기록하는 래퍼
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) writeHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// 3. 요청 메서드,경로,상태 코드, 소요 시간을 기록하는 미들웨어
// 어떤요청,상태코드,duration을 한줄로 남김
func loggingMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// 핸들러가 WriteHeader를 명시적으로 부르지 않으면 기본 200 OK
		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}
		next.ServeHTTP(rec, r)
		reqID := getRequestID(r.Context())
		logger.Info("http request", "request_id", reqID, "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration_ms", time.Since(start).Milliseconds())
	})

}
