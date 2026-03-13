package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/betterde/go/src/echo"
	"github.com/betterde/go/src/platform"
	"github.com/betterde/go/src/platform/integration"
	"github.com/betterde/go/src/product"
	"github.com/betterde/go/src/schedule"
	"github.com/restatedev/sdk-go/server"
)

func main() {
	srv := server.NewRestate()

	srv.Bind(echo.BuildService())
	srv.Bind(product.BuildService())
	srv.Bind(platform.BuildService())
	srv.Bind(schedule.BuildService())
	srv.Bind(integration.BuildService())

	if err := srv.Start(context.Background(), ":8080"); err != nil {
		slog.Error("Failed to start restate server", "error", err.Error())
		os.Exit(1)
	}
}
