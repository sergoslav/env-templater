package main

import (
	"os"
	"path/filepath"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestExamples(t *testing.T) {
	for _, env := range []string{"dev", "debug"} {
		dest := filepath.Join(t.TempDir(), ".env")
		if err := generate("example/env-templater.yaml", "example/.env.template", dest, env); err != nil {
			t.Fatal(err)
		}
		if got, want := read(t, dest), read(t, "example/.env."+env); got != want {
			t.Errorf("%s: got %q, want %q", env, got, want)
		}
	}
}

func TestPreserveFiles(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config")
	src := filepath.Join(dir, "template")
	dest := filepath.Join(dir, "output")
	for path, data := range map[string]string{config: "environment: [{name: dev}]", src: "dev-X=1", dest: "original"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ source, out, env string }{{src, dest, "typo"}, {src, src, "dev"}, {src, config, "dev"}, {dir, dest, "dev"}} {
		before := read(t, tc.out)
		if err := generate(config, tc.source, tc.out, tc.env); err == nil {
			t.Errorf("expected error for %+v", tc)
		}
		if read(t, tc.out) != before {
			t.Fatal("overwritten", tc.out)
		}
	}
}

func TestRender(t *testing.T) {
	envs := []environment{{Name: "dev"}, {Name: "dev-us", Replacers: map[string]string{"x": "{{y}}", "y": "2"}}}
	got, err := render("device=1\r\ndev-X=1\ndev-us-X={{x}}/{{y}}/{{z}}", envs, "dev-us")
	if err != nil || got != "device=1\nX={{y}}/2/{{z}}\n" {
		t.Fatalf("%q, %v", got, err)
	}
}
