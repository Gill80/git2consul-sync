package app

import (
	"log/slog"
	"time"

	"github.com/Gill80/git2consul-sync/internal/config"
)

type Options struct {
	Logger *slog.Logger
	Config *config.FileConfig
	Once   bool
	DryRun bool
}

type App struct {
	logger *slog.Logger
	config *config.FileConfig
	once   bool
	dryRun bool
}

func New(opts Options) *App {
	return &App{
		logger: opts.Logger,
		config: opts.Config,
		once:   opts.Once,
		dryRun: opts.DryRun,
	}
}

func LoadConfig(path string) (*config.FileConfig, error) {
	return config.Load(path)
}

func (a *App) Run() error {
	a.logger.Info("starting application",
		"repos", len(a.config.Repos),
		"once", a.once,
		"dry_run", a.dryRun,
	)

	if a.once {
		return a.syncAll()
	}

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	if err := a.syncAll(); err != nil {
		a.logger.Error("initial sync failed", "error", err)
	}

	for range ticker.C {
		if err := a.syncAll(); err != nil {
			a.logger.Error("scheduled sync failed", "error", err)
		}
	}

	return nil
}

func (a *App) syncAll() error {
	for _, repo := range a.config.Repos {
		a.logger.Info("syncing repository",
			"name", repo.Name,
			"url", repo.URL,
			"branches", repo.Branches,
			"mount_point", repo.MountPoint,
		)

		if a.dryRun {
			a.logger.Info("dry-run enabled, skipping Consul write", "repo", repo.Name)
		}
	}
	return nil
}
