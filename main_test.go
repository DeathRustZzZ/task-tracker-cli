package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DeathRustZzZ/task-tracker-cli/internal/task"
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

func TestTaskPersistence(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "task-cli")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	run := func(args ...string) (string, string, error) {
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		return stdout.String(), stderr.String(), err
	}

	for _, description := range []string{"Купить хлеб", "Позвонить домой"} {
		if _, stderr, err := run("add", description); err != nil {
			t.Fatalf("add %q: %v\n%s", description, err, stderr)
		}
	}

	path := filepath.Join(dir, "tasks.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var tasks []task.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[0].Description != "Купить хлеб" || tasks[1].Description != "Позвонить домой" {
		t.Fatalf("unexpected saved tasks: %+v", tasks)
	}

	stdout, stderr, err := run("list")
	if err != nil {
		t.Fatalf("list: %v\n%s", err, stderr)
	}
	for _, task := range tasks {
		if !strings.Contains(stdout, task.ID.String()+" Description:"+task.Description) {
			t.Errorf("list output %q is missing task %+v", stdout, task)
		}
	}

	corrupted := []byte("{")
	if err := os.WriteFile(path, corrupted, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "Новая задача"}, {"list"}} {
		stdout, stderr, err := run(args...)
		if _, ok := err.(*exec.ExitError); !ok || stdout != "" || !strings.Contains(stderr, "decode tasks.json") {
			t.Errorf("%v with malformed JSON: stdout=%q stderr=%q err=%v", args, stdout, stderr, err)
		}
	}
	data, err = os.ReadFile(path)
	if err != nil || !bytes.Equal(data, corrupted) {
		t.Fatalf("malformed file changed: data=%q err=%v", data, err)
	}
}
