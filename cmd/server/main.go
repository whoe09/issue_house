package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chojo5195/issue_house/internal/config"
	"github.com/chojo5195/issue_house/internal/server"
)

func main() {

	cfg := config.Load()
	var logger *slog.Logger
	if cfg.Env == "prod" {
		logger = slog.New(
			slog.NewJSONHandler(
				os.Stdout, &slog.HandlerOptions{
					Level: slog.LevelInfo,
				},
			),
		)
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	}
	handler := server.NewHandler(logger)
	addr := ":" + cfg.Port

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,  // 핵심. client->http 요청 헤더를 다 보낼까지 기다리는 최대시간
		ReadTimeout:       10 * time.Second, // 요청헤더+Body 읽는 최대 시간
		WriteTimeout:      10 * time.Second, // 응답을 보낼 때까지 최대 시간
		IdleTimeout:       60 * time.Second, // HTTP Keep-Alive 연결이 유휴 상태로 유지되는 최대시간
	}

	/*
		Go 런타임 내부적으로 감시용 고루틴 + Done() 채널 생성
		감시
			os.Interrupt : Ctrl+C
			syscall.SIGERM : docker,systemd 종료 명령어
		감시 되면 ctx.Done() 채널 close 신호 보내는 예약
	*/
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// 백그라운드 goroutine http 서버용으로 계속 응답
	go func() {
		logger.Info("starting server", "addr", addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// 메인 goroutine에 신호가 감지된다면!
	// ctx.Done() 채널이 close 되기때문에 아래 줄들이 실행될 수 있다.
	<-ctx.Done()
	logger.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}
	logger.Info("server exited cleanly")

	//if err := http.ListenAndServe(addr, handler); err != nil {
	//	logger.Error("server failed", "error", err)
	//	os.Exit(1)
	//}
}
