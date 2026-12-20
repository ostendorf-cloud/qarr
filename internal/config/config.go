// SPDX-License-Identifier: Apache-2.0

// Package config reads the settings of qarr-api from the environment, once, and validates them.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
)

// Prefix is the start of the name of every setting.
const Prefix = "QARR_"

// The names of the settings.
const (
	EnvAPIKeys         = Prefix + "API_KEYS"
	EnvAPIKeysFile     = Prefix + "API_KEYS_FILE"
	EnvTrustedProxies  = Prefix + "TRUSTED_PROXIES"
	EnvListenAddr      = Prefix + "LISTEN_ADDR"
	EnvMetricsAddr     = Prefix + "METRICS_ADDR"
	EnvLogLevel        = Prefix + "LOG_LEVEL"
	defaultListenAddr  = ":8080"
	defaultMetricsAddr = ":9090"
)

// Config is the validated configuration of the process.
type Config struct {
	// ListenAddr is the address of the API listener, with /v1/codes and the health endpoints.
	ListenAddr string
	// MetricsAddr is the address of the listener of /metrics.
	MetricsAddr string
	// LogLevel is the lowest level that is logged.
	LogLevel slog.Level
	// Keys are the keys that may call. No key closes the API.
	Keys Keys
	// KeysFileEmpty is set when QARR_API_KEYS_FILE names a file that holds no key. The API is then
	// closed, as it is without the setting, and the process says so.
	KeysFileEmpty bool
	// TrustedProxies are the peers whose X-Forwarded-For and X-Request-ID are believed.
	TrustedProxies []netip.Prefix
}

// Load reads the settings through getenv and readFile and validates them. The error names the
// setting and never holds a key.
func Load(getenv func(string) string, readFile func(string) ([]byte, error)) (Config, error) {
	cfg := Config{
		ListenAddr:  valueOr(getenv(EnvListenAddr), defaultListenAddr),
		MetricsAddr: valueOr(getenv(EnvMetricsAddr), defaultMetricsAddr),
	}
	if cfg.ListenAddr == cfg.MetricsAddr {
		return Config{}, fmt.Errorf("%s and %s must differ, both are %q", EnvListenAddr, EnvMetricsAddr, cfg.ListenAddr)
	}
	if level := strings.TrimSpace(getenv(EnvLogLevel)); level != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(level)); err != nil {
			return Config{}, fmt.Errorf("%s: %q is not a log level (debug, info, warn, error)", EnvLogLevel, level)
		}
	}

	keys, err := loadKeys(getenv, readFile)
	switch {
	case errors.Is(err, errEmptyFile):
		cfg.KeysFileEmpty = true
	case err != nil:
		return Config{}, err
	}
	cfg.Keys = keys

	proxies, err := parseProxies(getenv(EnvTrustedProxies))
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", EnvTrustedProxies, err)
	}
	cfg.TrustedProxies = proxies
	return cfg, nil
}

func valueOr(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

// errEmptyFile is the answer for a keys file that holds no key. An empty file is what Compose
// mounts when no file was made, and it closes the API like a missing setting does.
var errEmptyFile = errors.New("the keys file holds no key")

// loadKeys reads the keys from the one setting that is set. With neither set the list is empty.
func loadKeys(getenv func(string) string, readFile func(string) ([]byte, error)) (Keys, error) {
	list, path := getenv(EnvAPIKeys), strings.TrimSpace(getenv(EnvAPIKeysFile))
	name := EnvAPIKeys
	switch {
	case strings.TrimSpace(list) != "" && path != "":
		return Keys{}, fmt.Errorf("set %s or %s, not both", EnvAPIKeys, EnvAPIKeysFile)
	case path != "":
		data, err := readFile(path)
		if err != nil {
			return Keys{}, fmt.Errorf("%s: cannot read the file: %w", EnvAPIKeysFile, err)
		}
		list, name = string(data), EnvAPIKeysFile
	case strings.TrimSpace(list) == "":
		return Keys{}, nil
	}
	keys, err := ParseKeys(list)
	if errors.Is(err, ErrNoKeys) && name == EnvAPIKeysFile {
		return Keys{}, errEmptyFile
	}
	if err != nil {
		return Keys{}, fmt.Errorf("%s: %w", name, err)
	}
	return keys, nil
}

// parseProxies reads a comma separated list of CIDRs. A bare address counts as a host route.
func parseProxies(list string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for i, text := range strings.Split(list, ",") {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(text)
		if err != nil {
			addr, addrErr := netip.ParseAddr(text)
			if addrErr != nil {
				return nil, fmt.Errorf("entry %d: %w", i+1, errors.New("not a CIDR or an address"))
			}
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}
