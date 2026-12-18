package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/dl-alexandre/gdrv/internal/types"
	"github.com/dl-alexandre/gdrv/internal/utils"
)

func TestRunVersion(t *testing.T) {
	origArgs := os.Args
	t.Cleanup(func() { os.Args = origArgs })

	os.Args = []string{"gdrv", "version"}
	if code := run(); code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
}

func TestRunJSONParseErrorIsStructuredWithoutHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runWithArgs([]string{"--json", "--invalid-test-flag"}, &stdout, &stderr)
	if code != utils.ExitInvalidArgument {
		t.Fatalf("exit code = %d, want %d", code, utils.ExitInvalidArgument)
	}
	if stdout.Len() != 0 {
		t.Fatalf("machine-mode parse error wrote to stdout: %s", stdout.String())
	}
	if strings.Contains(stdout.String(), "Usage:") || strings.Contains(stdout.String(), "Flags:") {
		t.Fatalf("machine-mode parse error leaked help to stdout: %s", stdout.String())
	}

	var output types.CLIOutput
	if err := json.Unmarshal(stderr.Bytes(), &output); err != nil {
		t.Fatalf("stderr is not valid structured JSON: %v\n%s", err, stderr.String())
	}
	if output.Command != "parse" || len(output.Errors) != 1 {
		t.Fatalf("unexpected parse error envelope: %+v", output)
	}
	if output.Errors[0].Code != utils.ErrCodeInvalidArgument || output.Errors[0].Context["stage"] != "parse" {
		t.Fatalf("unexpected structured parse error: %+v", output.Errors[0])
	}
}

func TestMachineOutputRequestedSupportsOutputFlagForms(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{[]string{"--json"}, true},
		{[]string{"--output=json"}, true},
		{[]string{"--output", "json"}, true},
		{[]string{"--output=table"}, false},
	}
	for _, test := range tests {
		if got := machineOutputRequested(test.args); got != test.want {
			t.Errorf("machineOutputRequested(%v) = %v, want %v", test.args, got, test.want)
		}
	}
}

func TestHelpExitsWithoutDispatch(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := runWithArgs([]string{"--help"}, &stdout, &stderr); code != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), "Usage:") {
		t.Fatalf("help exited %d, diagnostic: %s", code, stderr.String())
	}
}
