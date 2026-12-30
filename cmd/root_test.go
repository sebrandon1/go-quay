package cmd

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebrandon1/go-quay/lib"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	testTokenFromFlag = "from-flag"
	testTokenFromEnv  = "from-env"
	testTokenFromFile = "from-file"
	testReadTokenErr  = "reading token file"
)

func resetRootFlags(t *testing.T) {
	t.Helper()
	origCfg := appCfg
	origFormat := outputFormat
	origVerbose := verbose
	origHTTPTimeout := httpTimeout
	origMaxRetries := maxRetries
	origRetryBackoff := retryBackoff
	origRetryMaxBackoff := retryMaxBackoff
	origCommand := executedCommand
	origConfigLoadErr := configLoadErr
	resetTokenAndURLFlags(t)
	resetVerboseFlag(t)
	resetRetryFlags(t)
	clearSilenceUsage(rootCmd)
	t.Cleanup(func() {
		resetTokenAndURLFlags(t)
		resetVerboseFlag(t)
		resetRetryFlags(t)
		clearSilenceUsage(rootCmd)
		outputFormat = origFormat
		verbose = origVerbose
		httpTimeout = origHTTPTimeout
		maxRetries = origMaxRetries
		retryBackoff = origRetryBackoff
		retryMaxBackoff = origRetryMaxBackoff
		appCfg = origCfg
		configLoadErr = origConfigLoadErr
		executedCommand = origCommand
		rootCmd.SetArgs([]string{})
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		getCmd.SetArgs([]string{})
		getCmd.SetOut(nil)
		getCmd.SetErr(nil)
	})
	outputFormat = outputJSON
	executedCommand = nil
	appCfg = appConfig{}
	configLoadErr = nil
}

func resetVerboseFlag(t *testing.T) {
	t.Helper()
	verbose = false
	for _, f := range []*pflag.Flag{
		rootCmd.PersistentFlags().Lookup("verbose"),
		repoCreateCmd.Flags().Lookup("verbose"),
		repoUpdateCmd.Flags().Lookup("verbose"),
		repoChangeVisibilityCmd.Flags().Lookup("verbose"),
		manifestAddLabelCmd.Flags().Lookup("verbose"),
	} {
		if f == nil {
			continue
		}
		f.Changed = false
		if err := f.Value.Set("false"); err != nil {
			t.Fatalf("reset verbose flag: %v", err)
		}
	}
}

func resetRetryFlags(t *testing.T) {
	t.Helper()
	maxRetries = 0
	retryBackoff = 500 * time.Millisecond
	retryMaxBackoff = 5 * time.Second
	for name, value := range map[string]string{
		"timeout":           defaultHTTPTimeout.String(),
		"max-retries":       "0",
		"retry-backoff":     "500ms",
		"retry-max-backoff": "5s",
	} {
		if f := rootCmd.PersistentFlags().Lookup(name); f != nil {
			f.Changed = false
			if err := f.Value.Set(value); err != nil {
				t.Fatalf("reset %s flag: %v", name, err)
			}
		}
	}
}

func resetTokenAndURLFlags(t *testing.T) {
	t.Helper()
	token = ""
	tokenFile = ""
	quayURL = lib.DefaultQuayURL
	dryRun = false
	for _, f := range []*pflag.Flag{
		rootCmd.Flag("token"),
		rootCmd.PersistentFlags().Lookup("token"),
	} {
		if f != nil {
			f.Changed = false
			if err := f.Value.Set(""); err != nil {
				t.Fatalf("reset token flag: %v", err)
			}
		}
	}
	for _, f := range []*pflag.Flag{
		rootCmd.Flag("token-file"),
		rootCmd.PersistentFlags().Lookup("token-file"),
	} {
		if f != nil {
			f.Changed = false
			if err := f.Value.Set(""); err != nil {
				t.Fatalf("reset token-file flag: %v", err)
			}
		}
	}
	for _, f := range []*pflag.Flag{
		rootCmd.Flag("quay-url"),
		rootCmd.PersistentFlags().Lookup("quay-url"),
	} {
		if f != nil {
			f.Changed = false
			if err := f.Value.Set(lib.DefaultQuayURL); err != nil {
				t.Fatalf("reset quay-url flag: %v", err)
			}
		}
	}
	for _, f := range []*pflag.Flag{
		rootCmd.Flag("dry-run"),
		rootCmd.PersistentFlags().Lookup("dry-run"),
	} {
		if f != nil {
			f.Changed = false
			if err := f.Value.Set("false"); err != nil {
				t.Fatalf("reset dry-run flag: %v", err)
			}
		}
	}
}

func TestTokenFlagExistsOnGetCmd(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("token")
	if flag == nil {
		t.Fatal("Expected --token flag on rootCmd, not found")
	}

	if flag.Annotations != nil {
		if _, found := flag.Annotations["cobra_annotation_bash_completion_one_required_flag"]; found {
			t.Error("Token flag should not be marked as required — it defaults to $QUAY_TOKEN")
		}
	}
}

func TestTokenFlagDefValueEmpty(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("token")
	if flag == nil {
		t.Fatal("Expected --token flag on rootCmd, not found")
	}
	if flag.DefValue != "" {
		t.Errorf("token flag DefValue must be empty so --help does not leak secrets, got %q", flag.DefValue)
	}
}

func TestTokenFlagOverridesEnvVar(t *testing.T) {
	resetRootFlags(t)

	flag := rootCmd.PersistentFlags().Lookup("token")
	if flag == nil {
		t.Fatal("Expected --token flag on rootCmd, not found")
	}

	err := flag.Value.Set("explicit-token")
	if err != nil {
		t.Fatalf("Failed to set token flag: %v", err)
	}

	if token != "explicit-token" {
		t.Errorf("Expected token to be 'explicit-token', got '%s'", token)
	}
}

func TestSetVersion(t *testing.T) {
	SetVersion("v1.2.3")
	if rootCmd.Version != "v1.2.3" {
		t.Errorf("Expected version 'v1.2.3', got '%s'", rootCmd.Version)
	}
}

func TestRootCommandUse(t *testing.T) {
	if rootCmd.Use != cliName {
		t.Errorf("Expected root command Use %q, got %q", cliName, rootCmd.Use)
	}
}

func TestQuayURLFlagExists(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("quay-url")
	if flag == nil {
		t.Fatal("Expected --quay-url flag on rootCmd, not found")
	}
	if flag.DefValue != lib.DefaultQuayURL {
		t.Errorf("quay-url flag DefValue = %q, want %q", flag.DefValue, lib.DefaultQuayURL)
	}
}

func TestHelpDoesNotLeakToken(t *testing.T) {
	resetRootFlags(t)

	const envSecret = "env-secret-token-must-not-appear"
	const cfgSecret = "cfg-secret-token-must-not-appear"
	t.Setenv("QUAY_TOKEN", envSecret)
	appCfg.Token = cfgSecret

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{cmdGet, flagHelp})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("help should not error: %v", err)
	}

	out := buf.String()
	if strings.Contains(out, envSecret) {
		t.Error("help output leaked QUAY_TOKEN")
	}
	if strings.Contains(out, cfgSecret) {
		t.Error("help output leaked config file token")
	}
}

func TestVerboseFlagLogsRedactedRequestToStderrAndKeepsJSONOnStdout(t *testing.T) {
	resetRootFlags(t)
	const secretToken = "verbose-test-secret-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+secretToken {
			t.Errorf("Authorization header = %q, want bearer token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"username":"test-user"}`))
	}))
	defer server.Close()

	var stderr bytes.Buffer
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs([]string{"-v", "info", cmdUser, testTokenFlag, secretToken, testQuayURLFlag, server.URL})
	stdout := captureStdout(t, func() {
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("execute verbose user info: %v", err)
		}
	})

	if !strings.Contains(stderr.String(), "HTTP GET "+server.URL+"/user status=200") {
		t.Fatalf("stderr missing request log: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "attempt=1") {
		t.Errorf("stderr missing attempt number: %q", stderr.String())
	}
	if strings.Contains(stderr.String(), secretToken) {
		t.Errorf("stderr leaked token: %q", stderr.String())
	}
	if !strings.Contains(stdout, `"username": "test-user"`) {
		t.Errorf("stdout missing user JSON: %q", stdout)
	}
}

func TestResolveFlag(t *testing.T) {
	const (
		fromFlag   = testTokenFromFlag
		fromEnv    = testTokenFromEnv
		fromConfig = "from-config"
	)

	tests := []struct {
		name      string
		changed   bool
		flagValue string
		fallbacks []string
		want      string
	}{
		{name: "flag wins when changed", changed: true, flagValue: fromFlag, fallbacks: []string{fromEnv, fromConfig}, want: fromFlag},
		{name: "empty flag wins when changed", changed: true, flagValue: "", fallbacks: []string{fromEnv}, want: ""},
		{name: "env when flag unchanged", changed: false, flagValue: "ignored-default", fallbacks: []string{fromEnv, fromConfig}, want: fromEnv},
		{name: "config when env empty", changed: false, flagValue: "", fallbacks: []string{"", fromConfig, "fallback"}, want: fromConfig},
		{name: "fallback when others empty", changed: false, flagValue: "", fallbacks: []string{"", "", lib.DefaultQuayURL}, want: lib.DefaultQuayURL},
		{name: "all empty", changed: false, flagValue: "", fallbacks: []string{"", ""}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveFlag(tt.changed, tt.flagValue, tt.fallbacks...)
			if got != tt.want {
				t.Errorf("resolveFlag() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPersistentPreRunResolvesTokenFromEnv(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", testTokenFromEnv)

	if err := persistentPreRunE(rootCmd, nil); err != nil {
		t.Fatalf("PersistentPreRunE: %v", err)
	}
	if token != testTokenFromEnv {
		t.Errorf("token = %q, want %q", token, testTokenFromEnv)
	}
}

func TestPersistentPreRunResolvesTokenFromConfig(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", "")
	appCfg.Token = "from-config"

	if err := persistentPreRunE(rootCmd, nil); err != nil {
		t.Fatalf("PersistentPreRunE: %v", err)
	}
	if token != "from-config" {
		t.Errorf("token = %q, want %q", token, "from-config")
	}
}

func TestPersistentPreRunFlagOverridesEnv(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", testTokenFromEnv)
	token = testTokenFromFlag
	if f := rootCmd.Flag("token"); f != nil {
		f.Changed = true
	}

	if err := persistentPreRunE(rootCmd, nil); err != nil {
		t.Fatalf("PersistentPreRunE: %v", err)
	}
	if token != testTokenFromFlag {
		t.Errorf("token = %q, want %q", token, testTokenFromFlag)
	}
}

func TestPersistentPreRunResolvesQuayURLFromEnv(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", testTokenFromEnv)
	t.Setenv("QUAY_URL", "https://custom.example/api/v1")

	if err := persistentPreRunE(rootCmd, nil); err != nil {
		t.Fatalf("PersistentPreRunE: %v", err)
	}
	if quayURL != "https://custom.example/api/v1" {
		t.Errorf("quayURL = %q, want custom env URL", quayURL)
	}
}

func TestTokenFileFlagExists(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("token-file")
	if flag == nil {
		t.Fatal("Expected --token-file flag on rootCmd, not found")
	}
	if flag.DefValue != "" {
		t.Errorf("token-file flag DefValue must be empty, got %q", flag.DefValue)
	}
}

func TestReadTokenFile(t *testing.T) {
	dir := t.TempDir()
	write := func(t *testing.T, name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return path
	}

	tests := []struct {
		name    string
		path    string
		wantErr string
		want    string
	}{
		{name: "trailing newline trimmed", path: write(t, "newline", "abc\n"), want: "abc"},
		{name: "surrounding whitespace trimmed", path: write(t, "spaces", "  abc \n\t"), want: "abc"},
		{name: "missing file", path: filepath.Join(dir, "missing"), wantErr: testReadTokenErr},
		{name: "empty file", path: write(t, "empty", ""), wantErr: "is empty"},
		{name: "whitespace only", path: write(t, "blank", " \n\t"), wantErr: "is empty"},
		{name: "directory", path: dir, wantErr: testReadTokenErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readTokenFile(tt.path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("readTokenFile() error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("readTokenFile() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("readTokenFile() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPersistentPreRunResolvesTokenFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token")
	if err := os.WriteFile(path, []byte("from-file\n"), 0o600); err != nil {
		t.Fatalf("write token file: %v", err)
	}

	tests := []struct {
		name     string
		envToken string
		envFile  string
		setToken bool
		setFile  bool
		filePath string
		tokenVal string
		want     string
		wantErr  string
	}{
		{name: "flag reads file", setFile: true, filePath: path, want: testTokenFromFile},
		{name: "env reads file", envFile: path, want: testTokenFromFile},
		{name: "file beats env token", envToken: testTokenFromEnv, setFile: true, filePath: path, want: testTokenFromFile},
		{name: "token flag beats token file", envToken: testTokenFromEnv, setToken: true, tokenVal: testTokenFromFlag, setFile: true, filePath: path, want: testTokenFromFlag},
		{name: "flag path beats env path", envFile: filepath.Join(dir, "missing"), setFile: true, filePath: path, want: testTokenFromFile},
		{name: "empty flag path falls back to env path", envFile: path, setFile: true, filePath: "", want: testTokenFromFile},
		{name: "missing file errors", setFile: true, filePath: filepath.Join(dir, "missing"), wantErr: testReadTokenErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetRootFlags(t)
			t.Setenv("QUAY_TOKEN", tt.envToken)
			t.Setenv("QUAY_TOKEN_FILE", tt.envFile)

			if tt.setFile {
				flag := rootCmd.PersistentFlags().Lookup("token-file")
				if err := flag.Value.Set(tt.filePath); err != nil {
					t.Fatalf("set --token-file: %v", err)
				}
				flag.Changed = true
			}
			if tt.setToken {
				flag := rootCmd.PersistentFlags().Lookup("token")
				if err := flag.Value.Set(tt.tokenVal); err != nil {
					t.Fatalf("set --token: %v", err)
				}
				flag.Changed = true
			}

			err := persistentPreRunE(rootCmd, nil)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("PersistentPreRunE: %v", err)
			}
			if token != tt.want {
				t.Errorf("token = %q, want %q", token, tt.want)
			}
		})
	}
}

func TestTokenFileSendsBearerHeader(t *testing.T) {
	resetRootFlags(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "token")
	if err := os.WriteFile(path, []byte("abc\n"), 0o600); err != nil {
		t.Fatalf("write token file: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer abc" {
			t.Errorf("Authorization header = %q, want %q", got, "Bearer abc")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"username":"test-user"}`))
	}))
	defer server.Close()

	rootCmd.SetArgs([]string{cmdInfo, cmdUser, "--token-file", path, testQuayURLFlag, server.URL})
	captureStdout(t, func() {
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("execute info user with --token-file: %v", err)
		}
	})
}

func TestPersistentPreRunRequiresToken(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", "")

	err := persistentPreRunE(rootCmd, nil)
	if err == nil {
		t.Fatal("expected error when token is missing")
	}
	if !strings.Contains(err.Error(), "authentication token required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestIsAuthenticationExemptCommand(t *testing.T) {
	if !isAuthenticationExemptCommand(configCmd) {
		t.Error("config command should be exempt from authentication")
	}
	if !isAuthenticationExemptCommand(completionCmd) {
		t.Error("completion command should be exempt from authentication")
	}
	if isAuthenticationExemptCommand(getCmd) {
		t.Error("get command should require authentication")
	}
	if isAuthenticationExemptCommand(nil) {
		t.Error("nil command should not be exempt from authentication")
	}
}

func TestPersistentPreRunInvalidOutputFormat(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", testTokenFromEnv)
	outputFormat = "xml"

	err := persistentPreRunE(rootCmd, nil)
	if err == nil {
		t.Fatal("expected error for invalid output format")
	}
	if !strings.Contains(err.Error(), "invalid output format") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExecuteHelp(t *testing.T) {
	resetRootFlags(t)

	oldArgs := os.Args
	os.Args = []string{cliName, flagHelp}
	t.Cleanup(func() {
		os.Args = oldArgs
		rootCmd.SetArgs([]string{})
		rootCmd.SetContext(context.Background())
	})

	if err := Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
}

// clearSilenceUsage restores the default on every command. persistentPreRunE
// silences usage on the command it runs for and nothing unsets it, so without
// this a test that ran a command would suppress the usage block a later test
// expects to see.
func clearSilenceUsage(command *cobra.Command) {
	command.SilenceUsage = false
	for _, child := range command.Commands() {
		clearSilenceUsage(child)
	}
}

// executeCapturingAll runs the root command with out and err pointed at one
// buffer so a test can see both the Error line and any usage block.
func executeCapturingAll(t *testing.T, args []string) (string, error) {
	t.Helper()
	resetRootFlags(t)

	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetErr(&output)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	return output.String(), err
}

func TestRuntimeErrorsOmitUsage(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name: "API failure",
			args: []string{
				cmdInfo, cmdRepository,
				"-n", "namespace-under-test", "-r", "repository-under-test",
				testTokenFlag, testTokenValue,
				testQuayURLFlag, testUnreachableURL,
			},
			wantErr: "getting repository",
		},
		{
			name:    "missing authentication token",
			args:    []string{cmdInfo, cmdRepository, "-n", "namespace-under-test", "-r", "repository-under-test"},
			wantErr: "authentication token required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("QUAY_TOKEN", "")
			output, err := executeCapturingAll(t, test.args)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, test.wantErr)
			}
			if !strings.Contains(output, "Error:") {
				t.Errorf("output = %q, want an Error line", output)
			}
			if strings.Contains(output, "Usage:") {
				t.Errorf("output = %q, want no usage block", output)
			}
		})
	}
}

func TestFlagErrorStillPrintsUsage(t *testing.T) {
	output, err := executeCapturingAll(t, []string{cmdInfo, cmdRepository, "--bogus-flag"})
	if err == nil {
		t.Fatal("expected an unknown-flag error")
	}
	if !strings.Contains(output, "Usage:") {
		t.Errorf("flag error output = %q, want a usage block", output)
	}
}

func TestVerbPathRequiresToken(t *testing.T) {
	resetRootFlags(t)
	t.Setenv("QUAY_TOKEN", "")

	rootCmd.SetArgs([]string{cmdCreate, cmdRepository, "-n", "ns", "-r", "repo"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error when token is missing on create repository")
	}
	if !strings.Contains(err.Error(), "authentication token required") {
		t.Errorf("unexpected error: %v", err)
	}
}
