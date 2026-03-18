package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/Gill80/git2consul-sync/internal/app"
	"github.com/Gill80/git2consul-sync/internal/version"
)

func main() {
	var (
		configPath string
		once       bool
		debug      bool
		logFormat  string
		showVer    bool
		dryRun     bool
	)

	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.BoolVar(&once, "once", false, "run once and exit")
	flag.BoolVar(&debug, "debug", false, "enable debug logs")
	flag.StringVar(&logFormat, "logfmt", "text", "log format: text|json")
	flag.BoolVar(&showVer, "version", false, "show version")
	flag.BoolVar(&dryRun, "dry-run", false, "compute changes without writing to Consul")
	flag.Parse()

	if showVer {
		fmt.Println(version.String())
		os.Exit(0)
	}

	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if logFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)

	if configPath == "" {
		logger.Error("missing required -config flag")
		os.Exit(2)
	}

	cfg, err := app.LoadConfig(configPath)
	if err != nil {
		logger.Error("unable to load config", "error", err)
		os.Exit(1)
	}

	a := app.New(app.Options{
		Logger: logger,
		Config: cfg,
		Once:   once,
		DryRun: dryRun,
	})

	if err := a.Run(); err != nil {
		logger.Error("application failed", "error", err)
		os.Exit(1)
	}
}

// legacy migration marker
