package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sebrandon1/go-quay/lib"
	"github.com/sebrandon1/go-toolbox/cobrautil"
	"github.com/spf13/cobra"
)

const defaultHTTPTimeout = 30 * time.Second

var (
	quayURL         string
	tokenFile       string
	dryRun          bool
	verbose         bool
	httpTimeout     time.Duration
	maxRetries      int
	retryBackoff    = 500 * time.Millisecond
	retryMaxBackoff = 5 * time.Second
)

var rootCmd = &cobra.Command{
	Use:   cliName,
	Short: "Quay CLI interacts with Quay.io API",
}

func SetVersion(v string) {
	cobrautil.SetVersion(rootCmd, v)
}

var getCmd = &cobra.Command{
	Use:   cmdGet,
	Short: "Get objects from Quay.io (legacy parent; prefer create/delete/update/list/info)",
}

// executedCommand is the command running right now. Cobra does not expose it to
// helpers called from RunE, so persistentPreRunE records it for them. The
// command is stored rather than its path because CommandPath allocates at every
// level of the tree and only the table-fallback note reads the result.
// The root path fallback assumes no subcommand replaces rootCmd's
// PersistentPreRunE.
var executedCommand *cobra.Command

func currentCommandPath() string {
	if executedCommand != nil {
		return executedCommand.CommandPath()
	}
	return rootCmd.CommandPath()
}

func persistentPreRunE(cmd *cobra.Command, _ []string) error {
	// Reaching this hook means the flags parsed, so any error from here on is a
	// runtime failure (auth, network, API). Printing the usage block for those
	// implies the invocation was malformed. Flag-parse errors never get this far,
	// so they still show usage.
	cmd.SilenceUsage = true
	executedCommand = cmd

	// A config file that exists but cannot be read would otherwise look exactly
	// like no config at all, and the authentication error would point the user
	// at a file that does contain a token.
	if configLoadErr != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: ignoring config file: %v\n", configLoadErr)
	}

	var err error
	token, err = resolveToken(flagChanged(cmd, "token"), flagChanged(cmd, "token-file"))
	if err != nil {
		return err
	}
	quayURL = resolveFlag(flagChanged(cmd, "quay-url"), quayURL, os.Getenv("QUAY_URL"), appCfg.QuayURL, lib.DefaultQuayURL)
	if httpTimeout < 0 {
		return fmt.Errorf("--timeout must be zero or greater")
	}
	if maxRetries < 0 {
		return fmt.Errorf("--max-retries must be zero or greater")
	}
	if retryBackoff < 0 {
		return fmt.Errorf("--retry-backoff must be zero or greater")
	}
	if retryMaxBackoff < 0 {
		return fmt.Errorf("--retry-max-backoff must be zero or greater")
	}

	if token == "" && !dryRun && commandRequiresAuthentication(cmd) {
		return fmt.Errorf(`authentication token required

Set QUAY_TOKEN, use --token/-t, point --token-file/$QUAY_TOKEN_FILE at a file containing
the token, or add it to the config file (%s).
Get your token at https://quay.io/organization/<org>?tab=applications`, configFilePath())
	}

	switch outputFormat {
	case outputJSON, outputYAML, outputTable, outputCSV:
		// valid
	default:
		return fmt.Errorf("invalid output format %q: must be json, yaml, table, or csv", outputFormat)
	}

	return nil
}

func isAuthenticationExemptCommand(cmd *cobra.Command) bool {
	for current := cmd; current != nil; current = current.Parent() {
		if current == configCmd || current == completionCmd {
			return true
		}
	}
	return false
}

func commandRequiresAuthentication(cmd *cobra.Command) bool {
	return !isAuthenticationExemptCommand(cmd) && (cmd != batchApplyCmd || !batchDryRun)
}

func flagChanged(cmd *cobra.Command, name string) bool {
	f := cmd.Flag(name)
	return f != nil && f.Changed
}

// envTokenFile names the environment variable that behaves like --token-file.
const envTokenFile = "QUAY_TOKEN_FILE" // #nosec G101 -- environment variable name, not a credential

// resolveToken returns the API token. Precedence: --token, then --token-file or
// $QUAY_TOKEN_FILE, then $QUAY_TOKEN, then the config file.
func resolveToken(tokenSet, tokenFileSet bool) (string, error) {
	if tokenSet {
		return token, nil
	}

	filePath := os.Getenv(envTokenFile)
	if tokenFileSet && tokenFile != "" {
		filePath = tokenFile
	}

	if filePath != "" {
		return readTokenFile(filePath)
	}

	return firstNonEmpty(os.Getenv("QUAY_TOKEN"), appCfg.Token), nil
}

// readTokenFile reads a token from path, trimming surrounding whitespace. A
// missing, unreadable, or empty file is an error. The file contents never
// appear in the error.
func readTokenFile(path string) (string, error) {
	data, err := os.ReadFile(path) // #nosec G304 G703 -- the operator supplies the token file path by design
	if err != nil {
		return "", fmt.Errorf("reading token file: %w", err)
	}

	value := strings.TrimSpace(string(data))
	if value == "" {
		return "", fmt.Errorf("token file %s is empty", path)
	}

	return value, nil
}

// resolveFlag returns flagValue when the flag was explicitly set; otherwise the first non-empty fallback.
func resolveFlag(changed bool, flagValue string, fallbacks ...string) string {
	if changed {
		return flagValue
	}
	return firstNonEmpty(fallbacks...)
}

// firstNonEmpty returns the first non-empty string from the given values.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func init() {
	rootCmd.PersistentPreRunE = persistentPreRunE
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", "", "Quay.io API token ($QUAY_TOKEN or config file)")
	rootCmd.PersistentFlags().StringVar(&tokenFile, "token-file", "", "Read the Quay.io API token from a file ($QUAY_TOKEN_FILE)")
	rootCmd.PersistentFlags().StringVar(&quayURL, "quay-url", lib.DefaultQuayURL, "Quay API base URL ($QUAY_URL or config file)")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Show API requests without sending them")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "O", "json", "Output format: json, yaml, table, or csv (csv is report-only)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Log HTTP requests and responses to stderr")
	rootCmd.PersistentFlags().DurationVar(&httpTimeout, "timeout", defaultHTTPTimeout, "Timeout per HTTP request (0 disables the timeout)")
	rootCmd.PersistentFlags().IntVar(&maxRetries, "max-retries", 0, "Maximum retries after the initial request; POST requests retry only on 429 (0 disables retries)")
	rootCmd.PersistentFlags().DurationVar(&retryBackoff, "retry-backoff", 500*time.Millisecond, "Initial delay between retry attempts")
	rootCmd.PersistentFlags().DurationVar(&retryMaxBackoff, "retry-max-backoff", 5*time.Second, "Maximum delay between retry attempts")
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(completionCmd)
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(batchCmd)
	getCmd.AddCommand(repositoryCmd)
	getCmd.AddCommand(billingCmd)
	getCmd.AddCommand(organizationCmd)
	getCmd.AddCommand(permissionsCmd)
	getCmd.AddCommand(tagCmd)
	getCmd.AddCommand(userCmd)
	getCmd.AddCommand(manifestCmd)
	getCmd.AddCommand(secscanCmd)
	getCmd.AddCommand(robotCmd)
	getCmd.AddCommand(searchCmd)
	getCmd.AddCommand(teamCmd)
	getCmd.AddCommand(buildCmd)
	getCmd.AddCommand(notificationCmd)
	getCmd.AddCommand(triggerCmd)
	getCmd.AddCommand(discoveryCmd)
	getCmd.AddCommand(errorTypeCmd)
	getCmd.AddCommand(messagesCmd)
	getCmd.AddCommand(prototypeCmd)
	getCmd.AddCommand(repotokenCmd)
	getCmd.AddCommand(logsCmd)
	getCmd.AddCommand(mirrorCmd)
}

// Execute executes the root command, canceling in-flight HTTP on interrupt.
func Execute() error {
	return cobrautil.Execute(rootCmd)
}
