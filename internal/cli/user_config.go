package cli

import (
	"fmt"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func invalidUserConfig(err error) error {
	return &engine.Error{Code: engine.CodeInvalidInput, Msg: err.Error(), Hint: "run 'rwiki config path' to locate the user configuration"}
}

// Load validates syntax in userconfig; validate the runtime presets here so
// config show, doctor, Auto and manual execution agree before starting a model.
func loadUserConfig() (*userconfig.Config, string, error) {
	cfg, path, err := userconfig.Load()
	if err != nil {
		return nil, path, invalidUserConfig(err)
	}
	invalid := func(field string, err error) (*userconfig.Config, string, error) {
		return nil, path, invalidUserConfig(fmt.Errorf("%s: %s: %w", path, field, err))
	}
	for _, name := range cfg.ExecutorNames() {
		p := cfg.Executors[name]
		if p.Type == userconfig.ExecutorAgent {
			if err := validateAgent(cfg, p); err != nil {
				return invalid("executors."+name, err)
			}
		}
	}
	if def := cfg.EffectiveDefault(); def != "" {
		r, _, err := cfg.ResolveExecutor(def)
		if err != nil {
			return invalid("default_executor", err)
		}
		switch r.Profile.Type {
		case userconfig.ExecutorAgent:
			if err := validateAgent(cfg, r.Profile); err != nil {
				return invalid("default_executor", err)
			}
		case userconfig.ExecutorAPI:
			if !r.Profile.ModelConfigured() {
				return invalid("default_executor", fmt.Errorf("API executor needs base_url and model"))
			}
		}
	}
	return cfg, path, nil
}

func validateAgent(cfg *userconfig.Config, profile userconfig.ExecutorProfile) error {
	if _, err := generate.BuildAgentSpecE(cfg, profile); err != nil {
		return err
	}
	// Codex has a closed set of values; API and other CLIs can define their own.
	if profile.Preset == "codex" {
		switch strings.TrimSpace(profile.ReasoningEffort) {
		case "", "none", "minimal", "low", "medium", "high", "xhigh", "max":
		default:
			return fmt.Errorf("codex reasoning_effort is not supported")
		}
	}
	return nil
}
