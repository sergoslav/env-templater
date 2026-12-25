package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"

	"go.yaml.in/yaml/v3"
)

type environment struct {
	Name      string            `yaml:"name"`
	Replacers map[string]string `yaml:"replacers"`
}

var version = "dev"

func buildVersion() string {
	if version == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}
	return version
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("env-templater", flag.ContinueOnError)
	option := func(short, long, value, help string) *string {
		p := flags.String(long, value, help)
		flags.StringVar(p, short, value, "alias for --"+long)
		return p
	}
	source := option("s", "source", ".env.template", "source template")
	dest := option("d", "dest", ".env", "output file to create or replace")
	env := option("e", "env", "dev", "environment name")
	config := option("c", "config", ".env-templater.yaml", "YAML configuration")
	preview := flags.Bool("dry-run", false, "print rendered output without writing a file")
	strict := flags.Bool("strict", false, "fail on unresolved placeholders")
	showVersion := flags.Bool("version", false, "print version and exit")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *showVersion {
		_, err := fmt.Fprintln(out, "env-templater", buildVersion())
		return err
	}
	result, err := generate(*config, *source, *env, *strict)
	if err != nil {
		return err
	}
	if *preview {
		_, err = io.WriteString(out, result)
		return err
	}
	if err := save(*config, *source, *dest, result); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Generated %s for %s\n", *dest, *env)
	return err
}

var placeholder = regexp.MustCompile(`{{[^{}\r\n]*}}`)

func generate(config, source, env string, strict bool) (string, error) {
	data, err := os.ReadFile(config)
	if err != nil {
		return "", err
	}
	var cfg struct {
		Environment []environment `yaml:"environment"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return "", fmt.Errorf("%s: %w", config, err)
	}
	template, err := os.ReadFile(source)
	if err != nil {
		return "", err
	}
	result, err := render(string(template), cfg.Environment, env)
	if err != nil {
		return "", fmt.Errorf("%s: %w", config, err)
	}

	if strict {
		if token := placeholder.FindString(result); token != "" {
			return "", fmt.Errorf("unresolved placeholder %s", token)
		}
	}
	return result, nil
}

func save(config, source, dest, result string) error {
	info, err := os.Lstat(dest)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: expected a regular output file", dest)
		}
		for _, path := range []string{source, config} {
			input, err := os.Stat(path)
			if err != nil {
				return err
			}
			if os.SameFile(info, input) {
				return fmt.Errorf("output would overwrite input %s", path)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// Keep the previous output intact until the new file is complete.
	f, err := os.CreateTemp(filepath.Dir(dest), ".env-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.WriteString(result)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), dest)
}

func render(template string, envs []environment, name string) (string, error) {
	prefixes := make(map[string]bool)
	var pairs []string
	for _, env := range envs {
		prefix := env.Name + "-"
		if env.Name == "" || prefixes[prefix] {
			return "", fmt.Errorf("empty or duplicate environment name %q", env.Name)
		}
		prefixes[prefix] = true
		if env.Name == name {
			for key, value := range env.Replacers {
				pairs = append(pairs, "{{"+key+"}}", value)
			}
		}
	}
	selected := name + "-"
	if !prefixes[selected] {
		return "", fmt.Errorf("unknown environment %q", name)
	}
	replacer := strings.NewReplacer(pairs...)
	var output strings.Builder
	for template != "" {
		var line string
		line, template, _ = strings.Cut(template, "\n")
		line = strings.TrimSuffix(line, "\r")
		// Prefer dev-us- over dev- regardless of configuration order.
		match := ""
		for prefix := range prefixes {
			if len(prefix) > len(match) && strings.HasPrefix(line, prefix) {
				match = prefix
			}
		}
		if match == "" || match == selected {
			output.WriteString(replacer.Replace(line[len(match):]))
			output.WriteByte('\n')
		}
	}
	return output.String(), nil
}
