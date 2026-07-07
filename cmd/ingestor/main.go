package ingestor

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gasonger0/go-webhooks/internal/ingestor/service"
	"github.com/gasonger0/go-webhooks/internal/ingestor/transport"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// TODO init logger
	err := godotenv.Load("./../../config/.env")

	if err != nil {
		// TODO log
		panic("Env file is unreachable")
	}

	dbTimeout, err := strconv.Atoi(os.Getenv("DB_CONN_TIMEOUT"))
	if err != nil {
		dbTimeout = 5
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(dbTimeout))
	defer cancel()

	dbPool, err := pgxpool.New(ctx, os.Getenv("GOOSE_DBSTRING"))

	svc := service.NewService(dbPool)

	handler := transport.NewHTTPHandler(svc)

	httpTimeout, err := strconv.Atoi(os.Getenv("SERVER_IO_TIMEOUT"))

	if err != nil {
		// Log: "http timeout in .env is invalid: %err. Using default value"
		httpTimeout = 60
	}
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  time.Second * time.Duration(httpTimeout),
		WriteTimeout: time.Second * time.Duration(httpTimeout),
	}

	srv.ListenAndServe()

	// Graceful Shutdown

	ch := make(chan os.Signal)

	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)

	go func() {
		select {
		case sig := <-ch:
			// TODO Logger
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(5))
			defer cancel()
			fmt.Printf("Got signal for shutdown: %s...\n", sig.String())
			srv.Shutdown(ctx)
			dbPool.Close()
		}
	}()

}
