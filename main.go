package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type environment struct {
	Name      string            `yaml:"name"`
	Replacers map[string]string `yaml:"replacers"`
}

func main() {
	source := flag.String("s", ".env.template", "source template")
	dest := flag.String("d", ".env", "output file to create or replace")
	env := flag.String("e", "dev", "environment name")
	config := flag.String("c", ".env-templater.yaml", "YAML configuration")
	flag.Parse()
	if err := generate(*config, *source, *dest, *env); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Generated %s for %s\n", *dest, *env)
}

func generate(config, source, dest, env string) error {
	data, err := os.ReadFile(config)
	if err != nil {
		return err
	}
	var cfg struct {
		Environment []environment `yaml:"environment"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("%s: %w", config, err)
	}
	template, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	result, err := render(string(template), cfg.Environment, env)
	if err != nil {
		return fmt.Errorf("%s: %w", config, err)
	}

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
