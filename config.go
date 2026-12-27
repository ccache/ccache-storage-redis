// SPDX-License-Identifier: MIT
// Copyright 2026 Joel Rosdahl

package main

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ccache/ccache-go-storage-helper"
)

type config struct {
	*storagehelper.Config
	URL                *url.URL
	ConnectionPoolSize int
	Password           *string
	PasswordFile       string
	Cluster            bool
	ClusterSeeds       []string
}

func parseConfig(logger *storagehelper.Logger) (*config, error) {
	baseConfig, err := storagehelper.ParseConfig(logger)
	if err != nil {
		return nil, err
	}

	parsedURL, err := url.Parse(baseConfig.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid CRSH_URL: %w", err)
	}
	cfg := &config{Config: baseConfig, URL: parsedURL}
	logger.Logf("URL: %s", cfg.URL)

	var passwordEnv, passwordFile *string
	for _, attribute := range cfg.Attributes {
		key := attribute.Key
		value := attribute.Value

		switch key {
		case "cluster":
			switch value {
			case "true":
				cfg.Cluster = true
			case "false":
				cfg.Cluster = false
			default:
				return nil, fmt.Errorf("cluster must be true or false")
			}
		case "cluster-seed":
			if !validClusterSeed(value) {
				return nil, fmt.Errorf("invalid cluster-seed: expected host:port")
			}
			cfg.ClusterSeeds = append(cfg.ClusterSeeds, value)
		case "password-env":
			passwordEnv = &value
		case "password-file":
			passwordFile = &value
		case "connection-pool-size":
			size, err := strconv.Atoi(value)
			if err != nil {
				cfg.Diagnostics = append(cfg.Diagnostics, fmt.Sprintf("error: invalid connection pool size %q: %v", value, err))
			} else if size <= 0 {
				cfg.Diagnostics = append(cfg.Diagnostics, fmt.Sprintf("error: invalid connection pool size %q: must be positive", value))
			} else {
				cfg.ConnectionPoolSize = size
			}
		default:
			warning := fmt.Sprintf("warning: unknown attribute: %s", attribute.Key)
			cfg.Diagnostics = append(cfg.Diagnostics, warning)
		}
	}

	if len(cfg.ClusterSeeds) > 0 && !cfg.Cluster {
		return nil, fmt.Errorf("cluster-seed requires cluster=true")
	}

	if passwordEnv != nil && passwordFile != nil {
		cfg.Diagnostics = append(cfg.Diagnostics, "error: password-env and password-file cannot be combined")
	} else if passwordEnv != nil {
		value, ok := os.LookupEnv(*passwordEnv)
		if *passwordEnv == "" || !ok {
			cfg.Diagnostics = append(cfg.Diagnostics, "error: password-env variable is unset or its name is empty")
		} else {
			cfg.Password = &value
		}
	} else if passwordFile != nil {
		if *passwordFile == "" {
			cfg.Diagnostics = append(cfg.Diagnostics, "error: password-file cannot be empty")
		} else if path, err := filepath.Abs(*passwordFile); err != nil {
			cfg.Diagnostics = append(cfg.Diagnostics, fmt.Sprintf("error: failed to resolve password-file: %v", err))
		} else {
			cfg.PasswordFile = path
		}
	}

	for _, diag := range cfg.Diagnostics {
		logger.Logf("%s", diag)
	}

	return cfg, nil
}

func validClusterSeed(address string) bool {
	host, port, err := net.SplitHostPort(address)
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	return err == nil && portErr == nil && portNumber > 0 && host != "" &&
		!strings.ContainsAny(host, ",@/\\?# \t\r\n")
}
