package app

import "log/slog"

// LegacyRuntime est une structure de transition.
// Elle permet de reconnecter progressivement la logique métier historique
// sans casser l'API de l'application moderne.
type LegacyRuntime struct {
	logger *slog.Logger
}

func NewLegacyRuntime(logger *slog.Logger) *LegacyRuntime {
	return &LegacyRuntime{logger: logger}
}

func (r *LegacyRuntime) RunDry(repoName string) {
	if r.logger != nil {
		r.logger.Info("legacy dry-run placeholder", "repo", repoName)
	}
}
