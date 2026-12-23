// Copyright 2026 Harness, Inc.
// Use of this source code is governed by the Polyform License
// that can be found in the LICENSE file.

package compiler

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	harness "github.com/drone/spec/dist/go"
)

func TestConvertRunStepScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("executes the compiled POSIX shell script")
	}
	tests := []struct {
		name, script, want string
		exitCode           int
	}{
		{"array runs all commands", "[\"printf first\", \"printf second\"]", "second", 0},
		{"later array command fails", "[\"echo hi\", \"exit 7\"]", "hi", 7},
		{"first array command fails", "[\"exit 9\", \"echo must-not-run\"]", "", 9},
		{"multiline string", "|\n            printf first\n            printf second", "second", 0},
		{"single array command", "[\"printf single\"]", "single", 0},
		{"quoting and shell state", "[\"word='two words'\", \"printf '%s' \\\"$word\\\"\"]", "\ntwo words", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := harness.ParseString("kind: pipeline\nversion: 1\nspec:\n  stages:\n  - type: ci\n    spec:\n      steps:\n      - type: run\n        spec:\n          script: " + tt.script + "\n")
			if err != nil {
				t.Fatal(err)
			}
			stage := config.Spec.(*harness.Pipeline).Stages[0]
			steps := convertStep(stage, stage.Spec.(*harness.StageCI).Steps[0])
			if len(steps) != 1 {
				t.Fatalf("got %d steps", len(steps))
			}
			step := steps[0]
			cmd := exec.Command("/bin/sh", "-c", step.Command[0])
			cmd.Env = []string{"DRONE_SCRIPT=" + step.Envs["DRONE_SCRIPT"]}
			output, err := cmd.CombinedOutput()
			exitCode := 0
			if err != nil {
				var exit *exec.ExitError
				if !errors.As(err, &exit) {
					t.Fatal(err)
				}
				exitCode = exit.ExitCode()
			}
			if exitCode != tt.exitCode {
				t.Fatalf("exit code %d, want %d; output %s", exitCode, tt.exitCode, output)
			}
			if tt.want != "" && !strings.Contains(string(output), tt.want) {
				t.Fatalf("output %q missing %q", output, tt.want)
			}
			if tt.name == "first array command fails" && strings.Contains(string(output), "\nmust-not-run") {
				t.Fatalf("ran command after failure: %s", output)
			}
		})
	}
}
