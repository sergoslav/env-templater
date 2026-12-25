package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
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
		if err := run([]string{"-c", "example/env-templater.yaml", "-s", "example/.env.template", "-d", dest, "-e", env}, io.Discard); err != nil {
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
		if err := run([]string{"-c", config, "-s", tc.source, "-d", tc.out, "-e", tc.env}, io.Discard); err == nil {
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

func TestPreviewAndStrict(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output")
	src := filepath.Join(dir, "template")
	args := []string{"--source", src, "--config", "example/env-templater.yaml", "--env", "debug", "--dest", dest}
	for path, data := range map[string]string{dest: "original", src: "dev-X={{skip}}\ndebug-Y={{db-host}}\nZ={{missing}}"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := run(append(args, "--dry-run"), &buf); err != nil || buf.String() != "Y=debughost\nZ={{missing}}\n" {
		t.Fatal(buf.String(), err)
	}
	for _, flags := range [][]string{{"--strict"}, {"--strict", "--dry-run"}} {
		buf.Reset()
		if err := run(append(args, flags...), &buf); err == nil || !strings.Contains(err.Error(), "{{missing}}") || buf.Len() != 0 {
			t.Fatal(err, buf.String())
		}
	}
	if read(t, dest) != "original" {
		t.Fatal("destination changed")
	}
}

func TestVersion(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"--version", "--config", "missing"}, &buf); err != nil || !strings.HasPrefix(buf.String(), "env-templater ") {
		t.Fatal(err, buf.String())
	}
}
