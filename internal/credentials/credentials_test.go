package credentials

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfig writes a credential file in a temporary directory and returns
// its path, so tests never read the developer's real config.
func writeConfig(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}
	return path
}

// resolverFor builds a Resolver over the given environment and config file.
func resolverFor(configPath string, env map[string]string) *Resolver {
	return &Resolver{
		Path: configPath,
		LookupEnv: func(name string) string {
			return env[name]
		},
	}
}

func TestResolver_OpenRouterKey_EnvironmentWinsOverConfigFile(t *testing.T) {
	configPath := writeConfig(t, "[openrouter]\napi_key = \"file-key\"\n")
	r := resolverFor(configPath, map[string]string{OpenRouterAPIKeyEnv: "env-key"})

	got, err := r.OpenRouterAPIKey()
	if err != nil {
		t.Fatalf("OpenRouterAPIKey() error = %v", err)
	}
	if got != "env-key" {
		t.Errorf("OpenRouterAPIKey() = %q, want the environment value", got)
	}
}

func TestResolver_OpenRouterKey_FallsBackToConfigFile(t *testing.T) {
	configPath := writeConfig(t, "# credentials\n\n[openrouter]\napi_key = \"file-key\"\n")
	r := resolverFor(configPath, nil)

	got, err := r.OpenRouterAPIKey()
	if err != nil {
		t.Fatalf("OpenRouterAPIKey() error = %v", err)
	}
	if got != "file-key" {
		t.Errorf("OpenRouterAPIKey() = %q, want the config-file value", got)
	}
}

func TestResolver_OpenCodeGoKey_ResolvesEnvironmentThenConfigFile(t *testing.T) {
	for name, tc := range map[string]struct {
		env        map[string]string
		configBody string
		want       string
	}{
		"dedicated env wins": {
			env:        map[string]string{OpenCodeGoAPIKeyEnv: "go-key", OpenCodeAPIKeyEnv: "shared-key"},
			configBody: "[opencode-go]\napi_key = \"file-key\"\n",
			want:       "go-key",
		},
		"empty dedicated env falls back to shared env": {
			env:        map[string]string{OpenCodeGoAPIKeyEnv: " ", OpenCodeAPIKeyEnv: "shared-key"},
			configBody: "[opencode-go]\napi_key = \"file-key\"\n",
			want:       "shared-key",
		},
		"no env falls back to config file": {
			env:        map[string]string{OpenCodeGoAPIKeyEnv: "", OpenCodeAPIKeyEnv: ""},
			configBody: "# OpenCode Go\n[opencode-go]\napi_key = \"file-key\"\n",
			want:       "file-key",
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := resolverFor(writeConfig(t, tc.configBody), tc.env)

			got, err := r.OpenCodeGoAPIKey()
			if err != nil {
				t.Fatalf("OpenCodeGoAPIKey() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("OpenCodeGoAPIKey() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResolver_OpenCodeGoKey_MissingErrorNamesBothVariablesAndPath(t *testing.T) {
	configPath := writeConfig(t, "[openrouter]\napi_key = \"openrouter-key\"\n")
	r := resolverFor(configPath, nil)

	_, err := r.OpenCodeGoAPIKey()
	if err == nil {
		t.Fatal("OpenCodeGoAPIKey() expected an error when no key is configured")
	}
	message := err.Error()
	for _, want := range []string{OpenCodeGoAPIKeyEnv, OpenCodeAPIKeyEnv, "[opencode-go]", configPath} {
		if !strings.Contains(message, want) {
			t.Errorf("error = %q, want it to mention %s", message, want)
		}
	}
	if strings.Contains(message, "openrouter-key") {
		t.Errorf("error leaked a credential value: %v", err)
	}
}

func TestResolver_OpenRouterKey_EnvEmptyStringFallsBackToConfigFile(t *testing.T) {
	configPath := writeConfig(t, "[openrouter]\napi_key = \"file-key\"\n")
	r := resolverFor(configPath, map[string]string{OpenRouterAPIKeyEnv: "   "})

	got, err := r.OpenRouterAPIKey()
	if err != nil {
		t.Fatalf("OpenRouterAPIKey() error = %v", err)
	}
	if got != "file-key" {
		t.Errorf("OpenRouterAPIKey() = %q, want the config-file value", got)
	}
}

func TestResolver_ConfigFile_DecodesEscapedQuotes(t *testing.T) {
	// A TOML basic string may contain an escaped double quote.
	configPath := writeConfig(t, "[openrouter]\napi_key = \"ab\\\"cd\"\n")
	r := resolverFor(configPath, nil)

	got, err := r.OpenRouterAPIKey()
	if err != nil {
		t.Fatalf("OpenRouterAPIKey() error = %v", err)
	}
	if want := `ab"cd`; got != want {
		t.Errorf("OpenRouterAPIKey() = %q, want %q", got, want)
	}
}

func TestResolver_ConfigFile_MalformedLineNamesLineWithoutValue(t *testing.T) {
	configPath := writeConfig(t, "[openrouter]\napi_key = secret-without-quotes\n")
	r := resolverFor(configPath, nil)

	_, err := r.OpenRouterAPIKey()
	if err == nil {
		t.Fatal("OpenRouterAPIKey() expected an error for a malformed config file")
	}
	message := err.Error()
	if !strings.Contains(message, "line 2") || !strings.Contains(message, configPath) {
		t.Errorf("error = %q, want the config path and offending line", message)
	}
	if strings.Contains(message, "secret-without-quotes") {
		t.Errorf("error leaked the config line contents: %v", err)
	}
}

func TestResolver_ConfigFile_UnreadablePathIsReported(t *testing.T) {
	// A directory cannot be read as a file, which exercises the read-error path
	// without depending on the test runner's user or umask.
	r := resolverFor(t.TempDir(), nil)

	_, err := r.OpenRouterAPIKey()
	if err == nil {
		t.Fatal("OpenRouterAPIKey() expected an error when the config path is unreadable")
	}
	if !strings.Contains(err.Error(), "credential config") {
		t.Errorf("error = %v, want it to name the credential config", err)
	}
}

func TestResolver_DefaultPathUsesUserConfigDir(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	wantPath := filepath.Join(configHome, "api-get", ConfigFile)
	gotPath, err := DefaultConfigPath()
	if err != nil {
		t.Fatalf("DefaultConfigPath() error = %v", err)
	}
	if gotPath != wantPath {
		t.Fatalf("DefaultConfigPath() = %q, want %q", gotPath, wantPath)
	}

	if err := os.MkdirAll(filepath.Dir(wantPath), 0o700); err != nil {
		t.Fatalf("create config dir: %v", err)
	}
	if err := os.WriteFile(wantPath, []byte("[openrouter]\napi_key = \"default-path-key\"\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	// A resolver with no explicit path must read exactly that file.
	got, err := (&Resolver{LookupEnv: func(string) string { return "" }}).OpenRouterAPIKey()
	if err != nil {
		t.Fatalf("OpenRouterAPIKey() error = %v", err)
	}
	if want := "default-path-key"; got != want {
		t.Errorf("OpenRouterAPIKey() = %q, want %q", got, want)
	}
}

func TestResolver_NewResolverReadsProcessEnvironment(t *testing.T) {
	t.Setenv(OpenRouterAPIKeyEnv, "process-env-key")

	got, err := NewResolver().OpenRouterAPIKey()
	if err != nil {
		t.Fatalf("OpenRouterAPIKey() error = %v", err)
	}
	if want := "process-env-key"; got != want {
		t.Errorf("OpenRouterAPIKey() = %q, want %q", got, want)
	}
}

func TestResolver_ConfigFile_RejectsMalformedInputWithoutEchoingValues(t *testing.T) {
	for name, body := range map[string]string{
		"unterminated header": "[openrouter\napi_key = \"secret-value\"\n",
		"empty table name":    "[]\napi_key = \"secret-value\"\n",
		"text after header":   "[openrouter] trailing\napi_key = \"secret-value\"\n",
		"key outside table":   "api_key = \"secret-value\"\n",
		"missing equals":      "[openrouter]\napi_key \"secret-value\"\n",
		"empty key":           "[openrouter]\n= \"secret-value\"\n",
		"unquoted value":      "[openrouter]\napi_key = secret-value\n",
		"unterminated value":  "[openrouter]\napi_key = \"secret-value\n",
		"unsupported escape":  "[openrouter]\napi_key = \"secret-value\\q\"\n",
		"text after value":    "[openrouter]\napi_key = \"secret-value\" oops\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := resolverFor(writeConfig(t, body), nil)

			_, err := r.OpenRouterAPIKey()
			if err == nil {
				t.Fatalf("OpenRouterAPIKey() accepted malformed config %q", body)
			}
			if !strings.Contains(err.Error(), "line") {
				t.Errorf("error = %q, want the offending line number", err)
			}
			if strings.Contains(err.Error(), "secret-value") {
				t.Errorf("error leaked the config contents: %v", err)
			}
		})
	}
}

func TestResolver_OpenRouterKey_MissingErrorNamesSources(t *testing.T) {
	for name, configPath := range map[string]string{
		"empty section value": writeConfig(t, "[openrouter]\napi_key = \"\"\n"),
		"no config file":      filepath.Join(t.TempDir(), "absent", "config.toml"),
		"other section only":  writeConfig(t, "[opencode-go]\napi_key = \"other-key\"\n"),
	} {
		t.Run(name, func(t *testing.T) {
			r := resolverFor(configPath, map[string]string{OpenRouterAPIKeyEnv: "  "})

			_, err := r.OpenRouterAPIKey()
			if err == nil {
				t.Fatal("OpenRouterAPIKey() expected an error when no key is configured")
			}
			message := err.Error()
			for _, want := range []string{OpenRouterAPIKeyEnv, "[openrouter]", configPath} {
				if !strings.Contains(message, want) {
					t.Errorf("error = %q, want it to mention %s", message, want)
				}
			}
			if strings.Contains(message, "other-key") {
				t.Errorf("error leaked a credential value: %v", err)
			}
		})
	}
}
