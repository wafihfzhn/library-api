package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"library-api/internal/handler"

	"github.com/gin-gonic/gin"
)

// Define a config struct to hold all the configuration settings for our application.
// For now, the only configuration settings will be the network port that we want the
// server to listen on, and the name of the current operating environment for the
// application (development, staging, production, etc.). We will read in these
// configuration settings from command-line flags when the application starts.
type config struct {
	port int
	env  string
}

func main() {
	var cfg config

	// Read the value of the port and env command-line flags into the config struct. We
	// default to using the port number 8080 and the environment "development" if no
	// corresponding flags are provided.
	flag.IntVar(&cfg.port, "port", 8080, "API server port")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development|staging|production)")
	flag.Parse()

	router := gin.Default()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	h := &handler.Handler{Env: cfg.env}
	router.GET("/v1/healthcheck", h.HealthcheckHandler)

	// Start the HTTP server.
	addr := fmt.Sprintf(":%d", cfg.port)
	logger.Info("starting server", "addr", addr, "env", cfg.env)

	if err := router.Run(addr); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
