package config

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("mon batch.bat", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	try := func(args ...string) (Config, error) {
		return parse(flag.NewFlagSet("test", flag.ContinueOnError), args)
	}

	if cfg, err := try(); err != nil || cfg.NoSsv || cfg.Cwd != "" {
		t.Errorf("sans paramètre : %+v, %v", cfg, err)
	}
	cfg, err := try("-nossv", "-batch", "mon batch.bat")
	if err != nil || !cfg.NoSsv || cfg.Batch != "mon batch.bat" {
		t.Errorf("deux paramètres : %+v, %v", cfg, err)
	}
	if err := os.Mkdir("travail", 0o755); err != nil {
		t.Fatal(err)
	}
	cfg, err = try("-cwd", "travail")
	if err != nil || !filepath.IsAbs(cfg.Cwd) || filepath.Base(cfg.Cwd) != "travail" {
		t.Errorf("-cwd : %+v, %v", cfg, err)
	}
	for _, args := range [][]string{{"-cwd", "absent"}, {"-cwd", "mon batch.bat"}, {"-nossv", "mon", "batch.bat"}} {
		if _, err := try(args...); err == nil {
			t.Errorf("%q : erreur attendue", args)
		}
	}
}

func TestBatchPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("mon batch.bat", nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if path, err := (Config{}).BatchPath(); path != "" || err != nil {
		t.Errorf("sans batch : %q, %v", path, err)
	}
	path, err := Config{Batch: "mon batch.bat"}.BatchPath()
	if err != nil || !filepath.IsAbs(path) || filepath.Base(path) != "mon batch.bat" {
		t.Errorf("relatif : %q, %v", path, err)
	}
	if again, err := (Config{Batch: path}).BatchPath(); again != path || err != nil {
		t.Errorf("absolu : %q, %v", again, err)
	}
	for _, name := range []string{"absent.bat", dir} {
		if _, err := (Config{Batch: name}).BatchPath(); err == nil {
			t.Errorf("%q : erreur attendue", name)
		}
	}
}

func TestDebugPIN(t *testing.T) {
	try := func(pin string) (Config, string, error) {
		var out strings.Builder
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.SetOutput(&out)
		cfg, err := parse(fs, []string{"-debugpin", pin})
		if err != nil {
			out.WriteString(err.Error())
		}
		return cfg, out.String(), err
	}
	if cfg, _, err := try("1111"); err != nil || string(cfg.DebugPIN) != "1111" {
		t.Errorf("code valide : %v", err)
	}
	for _, pin := range []string{"98765", "98a7"} {
		if _, out, err := try(pin); err == nil || strings.Contains(out, pin) {
			t.Errorf("code invalide : %v, sortie %q", err, out)
		}
	}
}
