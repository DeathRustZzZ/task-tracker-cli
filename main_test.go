package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "task-cli")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	tests := []struct {
		name       string
		args       []string
		wantError  string
		wantOutput string
		wantStderr string
	}{
		{name: "add without description", args: []string{"add"}, wantError: "description is required"},
		{name: "add with extra argument", args: []string{"add", "первый", "второй"}, wantError: "exactly one"},
		{name: "no command", wantError: "No command provided. Usage:"},
		{name: "unknown command", args: []string{"unknown"}, wantError: `Unknown command: "unknown"`},
		{name: "add with blank description", args: []string{"add", "   "}, wantError: "description cannot be empty"},
		{name: "add with multiple words", args: []string{"add", "Купить хлеб"}, wantOutput: "Description:Купить хлеб Status:"},
		{name: "list", args: []string{"list"}, wantStderr: "Listing tasks"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binary, tt.args...)
			cmd.Dir = t.TempDir()
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if tt.wantError != "" {
				exit, ok := err.(*exec.ExitError)
				if !ok || exit.ExitCode() <= 0 {
					t.Errorf("expected nonzero exit code, got %v", err)
				}
				if !strings.Contains(stderr.String(), tt.wantError) {
					t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantError)
				}
				if stdout.Len() != 0 {
					t.Errorf("stdout = %q, want empty", stdout.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("run CLI: %v\n%s", err, &stderr)
			}
			if tt.wantOutput == "" && stdout.Len() != 0 || !strings.Contains(stdout.String(), tt.wantOutput) {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantOutput)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
