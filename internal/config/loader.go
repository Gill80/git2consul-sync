package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type FileConfig struct {
	LocalStore string       `json:"local_store" yaml:"local_store"`
	Webhook    Webhook      `json:"webhook" yaml:"webhook"`
	Repos      []Repository `json:"repos" yaml:"repos"`
}

type Webhook struct {
	Address string `json:"address" yaml:"address"`
	Port    int    `json:"port" yaml:"port"`
}

type Repository struct {
	Name           string      `json:"name" yaml:"name"`
	URL            string      `json:"url" yaml:"url"`
	Branches       []string    `json:"branches" yaml:"branches"`
	SourceRoot     string      `json:"source_root" yaml:"source_root"`
	ExpandKeys     bool        `json:"expand_keys" yaml:"expand_keys"`
	SkipBranchName bool        `json:"skip_branch_name" yaml:"skip_branch_name"`
	SkipRepoName   bool        `json:"skip_repo_name" yaml:"skip_repo_name"`
	MountPoint     string      `json:"mount_point" yaml:"mount_point"`
	Credentials    Credentials `json:"credentials" yaml:"credentials"`
	Hooks          Hooks       `json:"hooks" yaml:"hooks"`
}

type Credentials struct {
	Username   string     `json:"username" yaml:"username"`
	Password   string     `json:"password" yaml:"password"`
	PrivateKey PrivateKey `json:"private_key" yaml:"private_key"`
}

type PrivateKey struct {
	KeyPath  string `json:"pk_key" yaml:"pk_key"`
	Username string `json:"pk_username" yaml:"pk_username"`
	Password string `json:"pk_password" yaml:"pk_password"`
}

type Hooks struct {
	Type     string `json:"type" yaml:"type"`
	Interval int    `json:"interval" yaml:"interval"`
	URL      string `json:"url" yaml:"url"`
}

func Load(path string) (*FileConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := &FileConfig{
		LocalStore: os.TempDir(),
		Webhook: Webhook{
			Port: 9000,
		},
	}

	switch filepath.Ext(path) {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(b, cfg); err != nil {
			return nil, fmt.Errorf("parse yaml: %w", err)
		}
	default:
		if err := json.Unmarshal(b, cfg); err != nil {
			return nil, fmt.Errorf("parse json: %w", err)
		}
	}

	return cfg, nil
}
