package cmd

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const testPrintFieldValue = "sample"
const testLatestTagName = "latest"
const testHeaderCount = "COUNT"
const testHTTPTimeoutFlag = "--timeout"

func writeResponse(t *testing.T, w http.ResponseWriter, body []byte) {
	t.Helper()
	if _, err := w.Write(body); err != nil {
		t.Errorf("response write: %v", err)
	}
}

func copyStream(t *testing.T, r io.Reader) string {
	t.Helper()
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("io.Copy: %v", err)
	}
	return buf.String()
}

// captureStream redirects stream for the duration of fn and returns everything
// written to it. The restore after fn keeps the swap scoped to the call; the
// t.Cleanup is a safety net for fn calling t.Fatalf, which unwinds the goroutine
// without ever reaching that restore.
func captureStream(t *testing.T, stream **os.File, fn func()) string {
	t.Helper()
	previous := *stream
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	*stream = w
	t.Cleanup(func() {
		*stream = previous
		_ = w.Close()
		_ = r.Close()
	})
	fn()
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe writer: %v", err)
	}
	*stream = previous
	return copyStream(t, r)
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	return captureStream(t, &os.Stdout, fn)
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	return captureStream(t, &os.Stderr, fn)
}

func TestPrintJSON(t *testing.T) {
	testData := map[string]interface{}{
		"name":   testPrintFieldValue,
		"count":  42,
		"active": true,
	}

	output := captureStdout(t, func() {
		if err := printJSON(testData); err != nil {
			t.Fatalf("printJSON: %v", err)
		}
	})

	if !strings.Contains(output, `"name": "`+testPrintFieldValue+`"`) {
		t.Errorf("Expected name field in output, got: %s", output)
	}
	if !strings.Contains(output, `"count": 42`) {
		t.Errorf("Expected count field in output, got: %s", output)
	}
	if !strings.Contains(output, `"active": true`) {
		t.Errorf("Expected active field in output, got: %s", output)
	}

	lines := strings.Split(output, "\n")
	foundIndented := false
	for _, line := range lines {
		if strings.HasPrefix(line, "  ") {
			foundIndented = true
			break
		}
	}
	if !foundIndented {
		t.Error("Expected indented JSON output")
	}
}

func TestPrintJSONYAML(t *testing.T) {
	orig := outputFormat
	outputFormat = outputYAML
	t.Cleanup(func() { outputFormat = orig })

	output := captureStdout(t, func() {
		if err := printJSON(map[string]string{"field": testPrintFieldValue}); err != nil {
			t.Fatalf("printJSON: %v", err)
		}
	})

	if !strings.Contains(output, "field: "+testPrintFieldValue) {
		t.Errorf("expected YAML output, got: %s", output)
	}
	if strings.Contains(output, `"name"`) {
		t.Errorf("expected YAML not JSON, got: %s", output)
	}
}

func TestPrintJSONTableFallback(t *testing.T) {
	orig := outputFormat
	outputFormat = outputTable
	rootCmd.SetErr(&bytes.Buffer{})
	t.Cleanup(func() {
		outputFormat = orig
		rootCmd.SetErr(nil)
	})

	output := captureStdout(t, func() {
		if err := printJSON(map[string]string{testFlagName: testPrintFieldValue}); err != nil {
			t.Fatalf("printJSON: %v", err)
		}
	})

	if !strings.Contains(output, `"name": "`+testPrintFieldValue+`"`) {
		t.Errorf("expected JSON fallback for table mode, got: %s", output)
	}
}

func TestPrintTable(t *testing.T) {
	var printErr error
	output := captureStdout(t, func() {
		printErr = printTable([]string{tableHeaderName, testHeaderCount}, [][]string{{testLatestTagName, "2"}})
	})
	if printErr != nil {
		t.Fatalf("printTable: %v", printErr)
	}
	if !strings.Contains(output, tableHeaderName) || !strings.Contains(output, testHeaderCount) || !strings.Contains(output, testLatestTagName) || !strings.Contains(output, "2") {
		t.Errorf("expected aligned header and data row, got: %s", output)
	}
}

func TestPrintTableRejectsMismatchedRows(t *testing.T) {
	if err := printTable([]string{tableHeaderName, testHeaderCount}, [][]string{{testLatestTagName}}); err == nil {
		t.Fatal("expected an error for a row with the wrong number of columns")
	}
}

func TestPrintTableSanitizesCellSeparators(t *testing.T) {
	var printErr error
	output := captureStdout(t, func() {
		printErr = printTable([]string{"NAME", "DESCRIPTION"}, [][]string{{"robot", "CI\tbuild\naccount"}})
	})
	if printErr != nil {
		t.Fatalf("printTable: %v", printErr)
	}
	if !strings.Contains(output, "CI build account") {
		t.Errorf("expected cell separators to be replaced with spaces, got: %s", output)
	}
	if len(strings.Split(strings.TrimSpace(output), "\n")) != 2 {
		t.Errorf("expected one data row, got: %s", output)
	}
}

func TestPrintTableWithNoRows(t *testing.T) {
	var printErr error
	output := captureStdout(t, func() {
		printErr = printTable([]string{tableHeaderName, testHeaderCount}, nil)
	})
	if printErr != nil {
		t.Fatalf("printTable: %v", printErr)
	}
	if !strings.Contains(output, tableHeaderName) || len(strings.Split(strings.TrimSpace(output), "\n")) != 1 {
		t.Errorf("expected a header-only table, got: %s", output)
	}
}

func TestPrintAsJSONMarshalError(t *testing.T) {
	err := printAsJSON(make(chan int))
	if err == nil {
		t.Fatal("expected marshal error for channel type")
	}
	if !strings.Contains(err.Error(), "marshaling JSON") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetClient(t *testing.T) {
	origToken := token
	origURL := quayURL
	origVersion := rootCmd.Version
	t.Cleanup(func() {
		token = origToken
		quayURL = origURL
		rootCmd.Version = origVersion
	})

	token = "test-token"
	quayURL = "https://custom.example.com/api/v1"
	rootCmd.Version = "v9.9.9"

	client, err := getClient()
	if err != nil {
		t.Fatalf("getClient: %v", err)
	}
	if client.BearerToken != token {
		t.Errorf("BearerToken = %q, want %q", client.BearerToken, token)
	}
	if client.BaseURL != quayURL {
		t.Errorf("BaseURL = %q, want %q", client.BaseURL, quayURL)
	}
	if client.Version != "v9.9.9" {
		t.Errorf("Version = %q, want v9.9.9", client.Version)
	}
}

func TestGetClientTimeout(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want time.Duration
	}{
		{"default", nil, 30 * time.Second},
		{"longer", []string{testHTTPTimeoutFlag, "2m"}, 2 * time.Minute},
		{"unlimited", []string{testHTTPTimeoutFlag, "0"}, 0},
		{"dry run", []string{"--dry-run", testHTTPTimeoutFlag, "45s"}, 45 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetRootFlags(t)
			if err := rootCmd.ParseFlags(tc.args); err != nil {
				t.Fatal(err)
			}
			client, err := getClient()
			if err != nil {
				t.Fatal(err)
			}
			if client.HTTPClient.Timeout != tc.want {
				t.Errorf("timeout = %s, want %s", client.HTTPClient.Timeout, tc.want)
			}
		})
	}
}

func TestRejectNegativeTimeout(t *testing.T) {
	resetRootFlags(t)
	if err := rootCmd.ParseFlags([]string{testHTTPTimeoutFlag, "-1s"}); err != nil {
		t.Fatal(err)
	}
	if err := persistentPreRunE(rootCmd, nil); err == nil || !strings.Contains(err.Error(), testHTTPTimeoutFlag) {
		t.Fatalf("expected negative timeout error, got %v", err)
	}
}

func TestPrintJSONRejectsCSV(t *testing.T) {
	setCommandTestValue(t, &outputFormat, outputCSV)
	err := printJSON(map[string]string{testFlagName: testPrintFieldValue})
	if err == nil || !strings.Contains(err.Error(), "csv output is not available") {
		t.Fatalf("error = %v, want a csv-unavailable error", err)
	}
}
