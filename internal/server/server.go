package server

import (
	"fmt"
	"log/slog"
	"net/http"
)

func NewHandler(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "issue_house server is running\n")
	})

	mux.HandleFunc("GET /projects", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "list of projects\n")
	})

	mux.HandleFunc("POST /projects", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "project created\n")
	})

	mux.HandleFunc("GET /projects/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		fmt.Fprintf(w, "project detail: %s\n", id)
	})
	/*
			흐름도
			[클라이언트 요청:GET /panic-test]
		1. requestIDMiddleware 진입
			- 랜덤 ID 생성+X-Request-ID 헤더세팅+Context에 저장
		2. loggingMiddleware 진입
			- 시각,statusRecorder 생성
		3. recoverMiddleware 진입
			- defer recover() 설치
		4. mux (실제 핸들러 실행)
			- panic("simulated panic") 발생
		5. recoverMiddleware 탈출 (defer 실행)
		6. loggingMiddleware 탈출
		7. requestIDMiddleware 탈출
			[클라이언트 응답: HTTP 500 + X-Request-ID 헤더]
	*/
	return requestIDMiddleware(loggingMiddleware(recoverMiddleware(mux, logger), logger))
}
