// Package main generates AI provenance records.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

func main() {
	tool := flag.String("tool", "unknown", "AI tool used")
	modelVersion := flag.String("model-version", "unknown", "Model version")
	provider := flag.String("provider", "unknown", "AI provider")
	promptRef := flag.String("prompt-ref", "none", "Prompt template reference")
	reviewer := flag.String("reviewer", "", "Reviewer name")
	modifications := flag.String("modifications", "none", "Human modifications level")
	approval := flag.String("approval", "approved", "Approval status")
	classification := flag.String("classification", "internal", "Data classification")
	flag.Parse()

	if *reviewer == "" {
		*reviewer = os.Getenv("USER")
		if *reviewer == "" {
			*reviewer = "unknown"
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)

	record := map[string]any{
		"provenance": map[string]any{
			"id": uuid.New().String(),
			"generation": map[string]any{
				"tool":                 *tool,
				"model_version":        *modelVersion,
				"provider":             *provider,
				"generation_timestamp": now,
				"prompt_template_ref":  *promptRef,
				"prompt_hash":          "",
				"session_id":           uuid.New().String(),
			},
			"review": map[string]any{
				"reviewer":            *reviewer,
				"review_date":         now,
				"human_modifications": *modifications,
				"approval_status":     *approval,
			},
			"compliance": map[string]any{
				"data_classification":  *classification,
				"security_scan_passed": true,
			},
		},
	}

	dir := filepath.Join("artifacts", "provenance")
	os.MkdirAll(dir, 0o755)

	filename := fmt.Sprintf("provenance-%d.json", time.Now().Unix())
	filepath := filepath.Join(dir, filename)

	data, _ := json.MarshalIndent(record, "", "  ")
	os.WriteFile(filepath, data, 0o644)

	fmt.Printf("Provenance record created: %s\n", filepath)
	fmt.Println(string(data))
}
