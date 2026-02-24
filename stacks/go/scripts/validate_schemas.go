// Package main validates JSON artifacts against AEEF schemas.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func main() {
	fmt.Println("AEEF Schema Validation")
	fmt.Println("======================")
	fmt.Println()

	schemaDir := filepath.Join("..", "..", "shared", "schemas")
	artifactsDir := filepath.Join("artifacts")

	// Load schemas.
	fmt.Println("Loading schemas...")
	schemas, err := loadSchemas(schemaDir)
	if err != nil {
		fmt.Printf("Warning: %v\n", err)
	}

	if len(schemas) == 0 {
		fmt.Println("No schemas found. Validation skipped.")
		os.Exit(0)
	}

	fmt.Printf("\nLoaded %d schemas.\n\n", len(schemas))

	// Find artifacts.
	fmt.Println("Scanning for artifacts...")
	jsonFiles, err := findJSONFiles(artifactsDir)
	if err != nil || len(jsonFiles) == 0 {
		fmt.Println("No JSON artifacts found to validate. OK.")
		os.Exit(0)
	}

	hasErrors := false
	for _, f := range jsonFiles {
		if !validateFile(f, schemas) {
			hasErrors = true
		}
	}

	if hasErrors {
		fmt.Println("\nSchema validation FAILED.")
		os.Exit(1)
	}
	fmt.Println("\nAll artifacts valid.")
}

func loadSchemas(dir string) (map[string]*jsonschema.Schema, error) {
	schemas := make(map[string]*jsonschema.Schema)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return schemas, fmt.Errorf("schema directory not found: %s", dir)
	}

	compiler := jsonschema.NewCompiler()
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".schema.json") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		name := strings.TrimSuffix(entry.Name(), ".schema.json")

		schema, err := compiler.Compile(path)
		if err != nil {
			fmt.Printf("  Warning: failed to compile %s: %v\n", name, err)
			continue
		}
		schemas[name] = schema
		fmt.Printf("  Loaded schema: %s\n", name)
	}
	return schemas, nil
}

func findJSONFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(path, ".json") && !strings.HasSuffix(path, ".schema.json") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func validateFile(file string, schemas map[string]*jsonschema.Schema) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("  ✗ %s: read error: %v\n", file, err)
		return false
	}

	var content any
	if err := json.Unmarshal(data, &content); err != nil {
		fmt.Printf("  ✗ %s: invalid JSON: %v\n", file, err)
		return false
	}

	for name, schema := range schemas {
		if err := schema.Validate(content); err == nil {
			fmt.Printf("  ✓ %s validates against %s\n", file, name)
			return true
		}
	}

	fmt.Printf("  ✗ %s: does not match any known schema\n", file)
	return false
}
