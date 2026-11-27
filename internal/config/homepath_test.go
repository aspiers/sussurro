package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir reads this on Windows
	return home
}

func TestExpandHome(t *testing.T) {
	home := setTestHome(t)
	for _, tc := range []struct{ in, want string }{
		{"~", home},
		{"~/.sussurro/models/a.bin", filepath.Join(home, ".sussurro", "models", "a.bin")},
		{"/abs/a.bin", "/abs/a.bin"},
		{"models/a.bin", "models/a.bin"},
		{"~other/a.bin", "~other/a.bin"},
		{"a/~/b", "a/~/b"},
		{"", ""},
	} {
		if got := ExpandHome(tc.in); got != tc.want {
			t.Errorf("ExpandHome(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestContractHome(t *testing.T) {
	home := setTestHome(t)
	for _, tc := range []struct{ in, want string }{
		{home, "~"},
		{filepath.Join(home, ".sussurro", "models", "a.bin"), "~/.sussurro/models/a.bin"},
		{filepath.Join(filepath.Dir(home), "elsewhere", "a.bin"), filepath.Join(filepath.Dir(home), "elsewhere", "a.bin")},
		{home + "sibling", home + "sibling"},
		{"models/a.bin", "models/a.bin"},
	} {
		if got := ContractHome(tc.in); got != tc.want {
			t.Errorf("ContractHome(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLoadConfigExpandsHomeRelativeModelPaths(t *testing.T) {
	home := setTestHome(t)
	body := strings.NewReplacer(
		`path: "models/ggml-base.bin"`, "path: '~/.sussurro/models/ggml-base.bin'\n    vad_path: ~/.sussurro/models/vad.bin",
		`path: "models/llm.gguf"`, `path: "~/.sussurro/models/llm.gguf"`,
	).Replace(legacyConfig)
	cfg, err := loadTestConfig(t, body)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	models := filepath.Join(home, ".sussurro", "models")
	for name, got := range map[string]string{
		"models.asr.path":     cfg.Models.ASR.Path,
		"models.asr.vad_path": cfg.Models.ASR.VADPath,
		"models.llm.path":     cfg.Models.LLM.Path,
	} {
		if !strings.HasPrefix(got, models+string(filepath.Separator)) {
			t.Errorf("%s = %q, want it under %q", name, got, models)
		}
	}
}

func TestLoadConfigExpandsHomeRelativeEnvironmentOverride(t *testing.T) {
	home := setTestHome(t)
	t.Setenv("SUSSURRO_MODELS_LLM_PATH", "~/llm.gguf")
	cfg, err := loadTestConfig(t, legacyConfig)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if want := filepath.Join(home, "llm.gguf"); cfg.Models.LLM.Path != want {
		t.Errorf("Models.LLM.Path = %q, want %q", cfg.Models.LLM.Path, want)
	}
}

func TestSaveModelPathKeepsHomeRelativeForm(t *testing.T) {
	home := setTestHome(t)
	body := strings.Replace(legacyConfig, `path: "models/llm.gguf"`, `path: "~/.sussurro/models/llm.gguf"`, 1)
	cfg, err := loadTestConfig(t, body)
	if err != nil {
		t.Fatal(err)
	}
	newPath := filepath.Join(home, ".sussurro", "models", "qwen3-sussurro-q8_0.gguf")
	if err := SaveModelPath(cfg, ModelRoleLLM, newPath); err != nil {
		t.Fatalf("SaveModelPath() error = %v", err)
	}
	written, err := os.ReadFile(cfg.SourcePath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), "path: '~/.sussurro/models/qwen3-sussurro-q8_0.gguf'") {
		t.Errorf("saved config lost the home-relative form:\n%s", written)
	}
	if !strings.Contains(string(written), `path: "models/ggml-base.bin"`) {
		t.Errorf("saving the LLM path changed the ASR path:\n%s", written)
	}
}

func TestSaveModelPathKeepsAbsoluteForm(t *testing.T) {
	home := setTestHome(t)
	oldPath := filepath.Join(home, ".sussurro", "models", "llm.gguf")
	body := strings.Replace(legacyConfig, `path: "models/llm.gguf"`, "path: "+YAMLPathLiteral(oldPath), 1)
	cfg, err := loadTestConfig(t, body)
	if err != nil {
		t.Fatal(err)
	}
	newPath := filepath.Join(home, ".sussurro", "models", "qwen3-sussurro-q8_0.gguf")
	if err := SaveModelPath(cfg, ModelRoleLLM, newPath); err != nil {
		t.Fatalf("SaveModelPath() error = %v", err)
	}
	written, err := os.ReadFile(cfg.SourcePath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), "path: "+YAMLPathLiteral(newPath)) {
		t.Errorf("saved config does not hold the absolute path %q:\n%s", newPath, written)
	}
}

func TestReplacePathInYAMLHomeRelative(t *testing.T) {
	home := setTestHome(t)
	oldPath := filepath.Join(home, ".sussurro", "models", "ggml-small.bin")
	newPath := filepath.Join(home, ".sussurro", "models", "ggml-large-v3-turbo.bin")
	content := "    path: '~/.sussurro/models/ggml-small.bin'\n"
	want := "    path: '~/.sussurro/models/ggml-large-v3-turbo.bin'\n"
	if got := ReplacePathInYAML(content, oldPath, newPath); got != want {
		t.Errorf("ReplacePathInYAML() = %q, want %q", got, want)
	}
}
