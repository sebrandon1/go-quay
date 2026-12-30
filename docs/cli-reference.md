# CLI Reference

Complete command reference for the `go-quay` CLI.

## Command structure

Preferred form is verb-first:

```bash
go-quay <verb> <resource> [flags]
```

| Verb | Purpose |
|------|---------|
| `create` | Create or add a resource |
| `delete` | Delete or remove a resource |
| `update` | Update, set, or change a resource |
| `list` | List resources |
| `info` | Show a single resource |

Examples:

```bash
go-quay create repository -n myorg -r myapp --visibility private
go-quay list repository -n myorg
go-quay info repository -n myorg -r myapp
go-quay delete repository -n myorg -r myapp --confirm
```

### Legacy `get` aliases

`go-quay get <resource> <action>` still works, but mutating actions under `get` are deprecated: they print a warning pointing at the verb-first command, and every mutating example below uses the verb-first form. Read-only groups that do not map to a single resource (`billing`, `logs`, `search`, `discovery`) remain under `get` only. The read-only examples below use the `get` form; `list` and `info` aliases exist for many of them and behave identically.

## Global flags and configuration

Every command inherits these flags:

| Flag | Env / config | Description |
|------|----------------|-------------|
| `--token` / `-t` | `QUAY_TOKEN` or config `token` | Quay.io API token |
| `--token-file` | `QUAY_TOKEN_FILE` | Read the token from a file, for CI and mounted secrets (trailing whitespace trimmed; an empty file is an error). Used when `--token` is not set; takes precedence over `QUAY_TOKEN` |
| `--quay-url` | `QUAY_URL` or config `quay-url` | API base URL (default `https://quay.io/api/v1`) |
| `--output` / `-O` | — | `json` (default), `yaml`, or `table`; `list pull-traffic` defaults to `table` |
| `--dry-run` | — | Show API requests without sending them |
| `--verbose` / `-v` | — | Log HTTP method, URL, status, duration, and attempt to stderr; credentials and request/response bodies are not logged |
| `--timeout` | — | Time limit per HTTP request, including reading the response body (default `30s`). Use `--timeout 2m` for slow exports or `--timeout 0` to disable the client timeout. |
| `--max-retries` | — | Retry failed requests this many times after the initial attempt; POST requests retry only on 429 (default `0`, disabled) |
| `--retry-backoff` | — | Initial delay between retry attempts (default `500ms`) |
| `--retry-max-backoff` | — | Maximum delay between retry attempts (default `5s`) |

The `-v` shorthand is already used by repository visibility options and manifest label values. On those four commands, use `--verbose` if request logging is needed; `-v` keeps its existing meaning.

Retries apply to HTTP 429 responses for every method. HTTP 5xx responses and retryable network errors are retried only for GET, HEAD, PUT, and DELETE, because a POST that fails that way may already have been applied. `--max-retries` counts attempts after the initial request and defaults to `0`, which disables retries. The backoff starts at `--retry-backoff`, doubles after each retryable failure, and is capped by `--retry-max-backoff`. A positive integer `Retry-After` value overrides the calculated delay; request context cancellation stops the wait.

Precedence: flags > environment variables > config file > built-in defaults.

Repository and log lists use Quay's `--next-page` cursor. [Repository lists](#list-repositories) also support client-side `--page` and `--limit`. Tag lists accept `--page` and `--limit`, repository search accepts `--page`, and build and trigger-build lists accept `--limit`. Repository and tag lists also accept `--all`, which fetches every page into one result and cannot be combined with the other pagination flags. Unset pagination flags preserve the endpoint's default behavior.

`--dry-run` blocks all Quay API requests and reports the method and URL; request bodies are omitted. Commands return a dry-run error because no API response is available. Read-only commands show their GET request without returning data. Local config commands are not affected.

## Compare tags

Compare two tags' manifest labels and vulnerability IDs. Added and removed entries describe the change from tag A to tag B. Security scan status is included for each tag so empty vulnerability deltas can be distinguished from scans without data.

```bash
go-quay diff tag -n myorg -r myrepo --tag-a previous --tag-b candidate
```

The command resolves each tag to a manifest digest, then fetches labels and security scan results for both manifests. This makes six API requests and can be affected by Quay rate limits.

`--output table` is supported by these commands; other commands keep their JSON fallback:

| Command | Table columns |
|---------|---------------|
| `get repository list` / `list repository` | Repository, pulls, recent pushes, tags, latest tag, last push, multi-arch |
| `get tag list` / `list tag` | Tag, digest, size, last modified, expiration |
| `get robot list` / `list robots` | Name, description, created, last accessed (tokens omitted) |
| `get organization members` / `list org-members` | Name, kind, team count, repository count |
| `get team list` / `list teams` | Name, role, member count, repository count |
| `get build list` / `list builds` | ID, phase, started, display name |
| `get trigger list` / `list triggers` | ID, service, enabled, active |
| `get notification list` / `list notifications` | UUID, title, event, method, failure count |
| `get secscan info` / `info secscan` | Status, feature and vulnerability totals, severity counts |
| `get mirror info` / `info mirror` | Enabled, mirror type, external ref, sync interval, sync start date, robot, tag rule, tag rule kind |
| `list pull-traffic` | Repository, pulls, pushes, share; with `--by-tag`: tags; with `--consumers`: puller, IP, last seen |

Every command accepts `--output table`, but only the commands above render columns. For the rest, the requested format is reported on stderr — `note: table output is not available for <command>; printing json` — and stdout still carries JSON, so a script expecting columns fails visibly instead of parsing a different shape.

Optional config file (YAML):

- Linux: `~/.config/go-quay/config.yaml`
- macOS: `~/Library/Application Support/go-quay/config.yaml`
- Windows: `%AppData%/go-quay/config.yaml`

```yaml
token: your-token
namespace: myorg
quay-url: https://quay.io/api/v1
```

`namespace` supplies the default for `--namespace` / `-n` on commands that use it.

Manage the CLI configuration:

```bash
go-quay config init
go-quay config path
go-quay config show
go-quay config show --show-token
```

`config init` prompts for the token, default namespace, and API URL. For automation, pass `--non-interactive --namespace NAMESPACE` and supply the token through `--token TOKEN`, `--token-file PATH`, `$QUAY_TOKEN_FILE`, `$QUAY_TOKEN`, or the existing config file; `--quay-url` is optional. The config file and its directory are created with owner-only permissions. `config show` redacts the token unless `--show-token` is supplied.

## Shell completion

Generate completion scripts for Bash, Zsh, Fish, or PowerShell:

```bash
go-quay completion bash
go-quay completion zsh
go-quay completion fish
go-quay completion powershell
```

Source the output in your shell or install it using that shell's standard completion setup. Completion generation does not require an API token.

## Batch repository operations

Apply repository create and delete operations from a YAML or JSON file, or pass `-f -` to read stdin. The document is validated before any API request is sent. Items run sequentially; by default the command continues after a failure, prints a result for each item, and exits with an error if any operation failed. Use `--fail-fast` to stop after the first failure. Batch deletes require `--confirm`.

```bash
go-quay batch apply --file examples/batch/repos.yaml --confirm --token "$QUAY_TOKEN"
cat examples/batch/repos.yaml | go-quay batch apply -f - --confirm --token "$QUAY_TOKEN"
go-quay batch apply -f examples/batch/repos.yaml --dry-run
```

The file schema is versioned with `apiVersion: go-quay/v1alpha1`. Each item has an `action`, `namespace`, and `repository`. Create items may also specify `visibility` (`private` by default) and `description`. Only `create` and `delete` actions are supported in this version. See [`examples/batch/repos.yaml`](../examples/batch/repos.yaml) for a complete file.

Results use the selected global output format (JSON by default) with `succeeded`, `failed`, `not_run`, or `dry_run` status for each item. A partial failure still produces the full result list before returning a non-zero exit status.

## Billing API

The billing API provides access to subscription plans, billing information, and invoices.

### Get available subscription plans
```bash
go-quay get billing plans --token YOUR_TOKEN
```

### Get user billing information
```bash
go-quay get billing user-info --token YOUR_TOKEN
go-quay get billing user-subscription --token YOUR_TOKEN
```

### Get organization billing information
```bash
go-quay get billing org-info --organization ORG_NAME --token YOUR_TOKEN
go-quay get billing org-subscription --organization ORG_NAME --token YOUR_TOKEN
go-quay get billing org-invoices --organization ORG_NAME --token YOUR_TOKEN
```

### User invoices (not supported)

`go-quay get billing user-invoices` exists for completeness but the Quay API has no user-invoice endpoint. The command always errors. Use `org-invoices` for organizations.

## Build API

Manage automated image builds from Dockerfiles.

### List builds for a repository
```bash
go-quay get build list \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --token YOUR_TOKEN
```

Add `--output table` for columns `ID`, `PHASE`, `STARTED`, and `DISPLAY NAME`.

### Get build details
```bash
go-quay get build info \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid BUILD_UUID \
  --token YOUR_TOKEN
```

### Get build logs
```bash
go-quay get build logs \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid BUILD_UUID \
  --token YOUR_TOKEN
```

### Request a new build
```bash
go-quay create build \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --archive-url "https://example.com/archive.tar.gz" \
  --tag latest \
  --token YOUR_TOKEN
```

### Get build status
```bash
go-quay get build status \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid BUILD_UUID \
  --token YOUR_TOKEN
```

### Cancel a build
```bash
go-quay delete build \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid BUILD_UUID \
  --confirm \
  --token YOUR_TOKEN
```

**Build Phases:**
- `waiting`: Build is queued
- `starting`: Build is starting
- `building`: Build is in progress
- `pushing`: Pushing built image
- `complete`: Build completed successfully
- `error`: Build failed

## Trigger API

Manage build triggers for automated builds when code is pushed to connected source repositories.

### List triggers for a repository
```bash
go-quay get trigger list \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --token YOUR_TOKEN
```

Add `--output table` for columns `ID`, `SERVICE`, `ENABLED`, and `ACTIVE`.

### Get trigger details
```bash
go-quay get trigger info \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --token YOUR_TOKEN
```

### Delete a trigger
```bash
go-quay delete trigger \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --token YOUR_TOKEN
```

### Enable a trigger
```bash
go-quay update trigger-enable \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --token YOUR_TOKEN
```

### Disable a trigger
```bash
go-quay update trigger-disable \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --token YOUR_TOKEN
```

### Manually start a build from trigger
```bash
go-quay create trigger-build \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --token YOUR_TOKEN

# Optionally specify a commit SHA
go-quay create trigger-build \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --commit-sha abc123def456 \
  --token YOUR_TOKEN
```

### Activate a trigger
```bash
go-quay create trigger \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --pull-robot ROBOT_NAME \
  --token YOUR_TOKEN
```

### List builds from a trigger
```bash
go-quay get trigger builds \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid TRIGGER_UUID \
  --limit 10 \
  --token YOUR_TOKEN
```

**Supported Trigger Services:**
- `github`: GitHub repository
- `gitlab`: GitLab repository
- `bitbucket`: Bitbucket repository
- `custom-git`: Custom git repository

## Repository Notification API

Manage webhooks for repository events.

### List notifications for a repository
```bash
go-quay get notification list \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --token YOUR_TOKEN
```

Add `--output table` for columns `UUID`, `TITLE`, `EVENT`, `METHOD`, and `FAILURES`.

### Get notification details
```bash
go-quay get notification info \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid NOTIFICATION_UUID \
  --token YOUR_TOKEN
```

### Create a webhook notification
```bash
go-quay create notification \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --event repo_push \
  --method webhook \
  --url "https://example.com/webhook" \
  --title "Push Webhook" \
  --token YOUR_TOKEN
```

### Create a Slack notification
```bash
go-quay create notification \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --event build_success \
  --method slack \
  --url "https://hooks.slack.com/services/..." \
  --title "Build Success" \
  --token YOUR_TOKEN
```

### Test a notification
```bash
go-quay update notification-test \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid NOTIFICATION_UUID \
  --token YOUR_TOKEN
```

### Reset notification failure count
```bash
go-quay update notification-reset \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid NOTIFICATION_UUID \
  --token YOUR_TOKEN
```

### Update a notification
```bash
go-quay update notification \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid NOTIFICATION_UUID \
  --event repo_push \
  --method webhook \
  --url "https://example.com/new-webhook" \
  --title "Updated Webhook" \
  --token YOUR_TOKEN
```

### Delete a notification
```bash
go-quay delete notification \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --uuid NOTIFICATION_UUID \
  --confirm \
  --token YOUR_TOKEN
```

**Supported Events:**
- `repo_push`: Image push to repository
- `build_queued`: Build has been queued
- `build_start`: Build has started
- `build_success`: Build completed successfully
- `build_failure`: Build failed
- `build_canceled`: Build was canceled
- `vulnerability_found`: New vulnerability discovered

**Supported Methods:**
- `webhook`: HTTP POST to a URL
- `email`: Email notification
- `slack`: Slack webhook

## Logs API

Repository, organization, and user activity logs with optional date range filtering.

Dates accept `MM/DD/YYYY` (the only form the Quay API honours) or `YYYY-MM-DD`,
which the client converts. Any other value is rejected instead of being sent,
because Quay ignores unparseable dates and falls back to a 48-hour window.

Aggregated logs accept at most 30 days per request, and Quay retains roughly 30
days of usage logs. Ranges outside the retention period return no data rather
than an error.

### Get aggregated repository logs
```bash
go-quay get logs repo-aggregated-logs \
  -n NAMESPACE \
  -r REPOSITORY \
  -s "2024-01-01" \
  -e "2024-01-07" \
  -t YOUR_TOKEN
```

### Get repository logs with date filtering
```bash
go-quay get logs repo-logs \
  -n NAMESPACE \
  -r REPOSITORY \
  --startdate "2024-05-01" \
  --enddate "2024-05-31" \
  -t YOUR_TOKEN
```

### Rank repositories by pull traffic

Both `list pull-traffic` and `report consumers` follow repository cursors for up to 20 Quay pages before ranking repositories.

```bash
# Last 30 days, every repository, ranked (table by default)
go-quay list pull-traffic -n NAMESPACE -t YOUR_TOKEN

# Top 5 repositories with their busiest tags
go-quay list pull-traffic -n NAMESPACE --top 5 --by-tag -t YOUR_TOKEN

# Top 5 repositories and who is pulling them
go-quay list pull-traffic -n NAMESPACE --top 5 --consumers -t YOUR_TOKEN

# Explicit range, machine-readable output
go-quay list pull-traffic -n NAMESPACE -s "2024-05-01" -e "2024-05-31" -O json -t YOUR_TOKEN
```

Without `--startdate`/`--enddate` the command covers the last 30 days, which is
about as far back as Quay retains usage logs. Longer ranges are split into 30-day
windows and summed. The report records the range Quay actually covered
(`covered_start`/`covered_end`) when retention is shorter than the request, and it
fails with an explicit token error instead of reporting zero traffic when Quay
answers an unauthenticated namespace listing with an empty result.

Output is a table unless `-O json`, `-O yaml`, or `-O csv` is given. Dates also
accept a relative value: `-s 30d` starts 30 days ago. `--by-tag` and
`--consumers` sample individual log entries (capped by `--max-pages`) and share a
single sample. `--consumers` groups pulls by puller identity, source IP and
user agent, which is what distinguishes one cluster pulling repeatedly from many
clusters.

### Show who is pulling a namespace
```bash
# Last 30 days, busiest 10 repositories, top 20 consumers
go-quay report consumers -n NAMESPACE -t YOUR_TOKEN

# Narrow the sample and export it
go-quay report consumers -n NAMESPACE --repos 5 --limit 10 -O csv -t YOUR_TOKEN
```

`report consumers` samples the busiest repositories and merges pulls by the same
puller and IP across them, so one row describes one cluster or CI identity. It
reports how many repositories that identity pulled and when it was last seen.
`--repos` controls how many repositories are sampled and `--max-pages` how many
log pages per repository.


### Get organization and user logs
```bash
# Organization logs
go-quay get logs org-logs -o ORG_NAME -t YOUR_TOKEN

# Organization aggregated logs
go-quay get logs org-aggregated-logs -o ORG_NAME -s "2024-01-01" -e "2024-01-31" -t YOUR_TOKEN

# User logs
go-quay get logs user-logs -t YOUR_TOKEN

# User aggregated logs
go-quay get logs user-aggregated-logs -s "2024-01-01" -e "2024-01-31" -t YOUR_TOKEN
```

### Export logs
```bash
# Export repository logs
go-quay create repo-logs-export \
  -n NAMESPACE \
  -r REPOSITORY \
  --start-time "2024-01-01T00:00:00Z" \
  --end-time "2024-01-31T23:59:59Z" \
  --callback-email "user@example.com" \
  -t YOUR_TOKEN

# Export organization logs
go-quay create org-logs-export \
  -o ORG_NAME \
  --start-time "2024-01-01T00:00:00Z" \
  --end-time "2024-01-31T23:59:59Z" \
  --callback-email "user@example.com" \
  -t YOUR_TOKEN

# Export user logs
go-quay create user-logs-export \
  --start-time "2024-01-01T00:00:00Z" \
  --end-time "2024-01-31T23:59:59Z" \
  --callback-email "user@example.com" \
  -t YOUR_TOKEN
```

## Repository API

Full CRUD operations for repository management.

### Get repository information with tags
```bash
go-quay info repository \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --token YOUR_TOKEN
```

### Create a new repository
```bash
go-quay create repository \
  --namespace myorg \
  --repository mynewrepo \
  --visibility private \
  --description "My new application repository" \
  --token YOUR_TOKEN
```

### Update repository settings
```bash
go-quay update repository \
  --namespace myorg \
  --repository myrepo \
  --description "Updated description" \
  --token YOUR_TOKEN
```

### Delete a repository
```bash
go-quay delete repository \
  --namespace myorg \
  --repository oldrepo \
  --confirm \
  --token YOUR_TOKEN
```

### List repositories

By default, `list repository` and `get repository list` return one Quay page. To continue, pass the `next_page` value from the JSON output to `--next-page` with the same filters. Stop when `next_page` is absent.

```bash
go-quay list repository \
  --namespace myorg \
  --token YOUR_TOKEN

# Continue from the previous JSON response
go-quay list repository -n myorg --next-page "$NEXT_PAGE" --token YOUR_TOKEN

# Fetch every page at once
go-quay list repository -n myorg --all --token YOUR_TOKEN

# With filters
go-quay list repository \
  --namespace myorg \
  --public \
  --starred \
  --popularity \
  --page 1 \
  --limit 50 \
  --table \
  --token YOUR_TOKEN
```

Setting `--page` or `--limit` selects a client-side slice. Both must be positive. The default page is 1 when only `--limit` is set, and the default limit is 10 when only `--page` is set. For example, `--page 2 --limit 5` returns repositories 6 through 10 in API order. The client walks from the start on each call, so use cursors for sequential reads.

A slice can end inside a Quay page. Its JSON reports `has_additional: true` when more results are available and omits `next_page`. Increase `--page` to continue. Neither numeric flag can be combined with `--next-page`.

`--all` returns every repository in one document with no `next_page` or `has_additional`. It sends one request per Quay page. With `--table`, it also fetches tags for every repository, so large namespaces take longer.

`--popularity` is a boolean: it includes pull-count scores. Combine with `--table` to sort by that score. There is no `--popularity stars` mode; use `--starred` to filter starred repositories.

### Change repository visibility
```bash
go-quay update visibility \
  --namespace myorg \
  --repository myrepo \
  --visibility public \
  --token YOUR_TOKEN
```

## Repository Permissions API

Manage who can access your repositories and what level of access they have.

### List repository permissions
```bash
go-quay get permissions list \
  --namespace myorg \
  --repository myrepo \
  --token YOUR_TOKEN
```

### Set user/robot permissions
```bash
go-quay update permission \
  --namespace myorg \
  --repository myrepo \
  --user john.doe \
  --role write \
  --token YOUR_TOKEN
```

### Remove permissions
```bash
go-quay delete permission \
  --namespace myorg \
  --repository myrepo \
  --user john.doe \
  --token YOUR_TOKEN
```

### User permissions
```bash
# List user permissions
go-quay get permissions user-permissions \
  --namespace myorg \
  --repository myrepo \
  --token YOUR_TOKEN

# Get specific user permission
go-quay get permissions user-permission \
  --namespace myorg \
  --repository myrepo \
  --user john.doe \
  --token YOUR_TOKEN

# Set user permission
go-quay update user-permission \
  --namespace myorg \
  --repository myrepo \
  --user john.doe \
  --role write \
  --token YOUR_TOKEN

# Delete user permission
go-quay delete user-permission \
  --namespace myorg \
  --repository myrepo \
  --user john.doe \
  --confirm \
  --token YOUR_TOKEN

# Get user transitive permission
go-quay get permissions user-transitive-permission \
  --namespace myorg \
  --repository myrepo \
  --user john.doe \
  --token YOUR_TOKEN
```

### Team permissions
```bash
# List team permissions
go-quay get permissions team-permissions \
  --namespace myorg \
  --repository myrepo \
  --token YOUR_TOKEN

# Get specific team permission
go-quay get permissions team-permission \
  --namespace myorg \
  --repository myrepo \
  --team developers \
  --token YOUR_TOKEN

# Set team permission
go-quay update team-permission \
  --namespace myorg \
  --repository myrepo \
  --team developers \
  --role write \
  --token YOUR_TOKEN

# Delete team permission
go-quay delete team-permission \
  --namespace myorg \
  --repository myrepo \
  --team developers \
  --confirm \
  --token YOUR_TOKEN
```

**Permission Roles:**
- `read`: Pull images and view repository
- `write`: Push images, pull images, and view repository
- `admin`: Full access including permission management

## Tag API

Tag management with detailed metadata, history, and operations.

### List repository tags
```bash
go-quay get tag list --namespace myorg --repository myapp --page 1 --limit 50 --output table --token YOUR_TOKEN

# Fetch every page at once
go-quay list tag --namespace myorg --repository myapp --all --token YOUR_TOKEN
```

Omit `--page` and `--limit` to use Quay's default page and result count.

### Get detailed tag information
```bash
go-quay get tag info \
  --namespace myorg \
  --repository myrepo \
  --tag v1.0.0 \
  --token YOUR_TOKEN
```

### Update tag metadata
```bash
go-quay update tag \
  --namespace myorg \
  --repository myrepo \
  --tag v1.0.0 \
  --expiration "2024-12-31T23:59:59Z" \
  --token YOUR_TOKEN
```

### Delete a specific tag
```bash
go-quay delete tag \
  --namespace myorg \
  --repository myrepo \
  --tag old-version \
  --confirm \
  --token YOUR_TOKEN
```

### View tag history
```bash
go-quay get tag history \
  --namespace myorg \
  --repository myrepo \
  --tag latest \
  --token YOUR_TOKEN
```

### Revert tag to previous state
```bash
go-quay update tag-revert \
  --namespace myorg \
  --repository myrepo \
  --tag latest \
  --manifest sha256:abc123... \
  --token YOUR_TOKEN
```

### Restore a deleted tag
```bash
go-quay update tag-restore \
  --namespace myorg \
  --repository myrepo \
  --tag deleted-tag \
  --manifest sha256:abc123... \
  --token YOUR_TOKEN
```

### Create or move a tag to a manifest
```bash
go-quay update tag-change \
  --namespace myorg \
  --repository myrepo \
  --tag latest \
  --manifest sha256:abc123... \
  --token YOUR_TOKEN
```

## Manifest API

Inspect and manage container image manifests, including layers, configuration, and labels.

### Get manifest information
```bash
go-quay get manifest info \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --token YOUR_TOKEN
```

### Delete a manifest
```bash
go-quay delete manifest \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --confirm \
  --token YOUR_TOKEN
```

### List manifest labels
```bash
go-quay get manifest labels \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --token YOUR_TOKEN
```

### Get a specific label
```bash
go-quay get manifest label \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --label-id label-123 \
  --token YOUR_TOKEN
```

### Add a label to a manifest
```bash
go-quay create manifest-label \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --key "environment" \
  --value "production" \
  --token YOUR_TOKEN
```

### Remove a label from a manifest
```bash
go-quay delete manifest-label \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --label-id label-123 \
  --token YOUR_TOKEN
```

## Security Scan (SecScan) API

Retrieve security vulnerability information for container images.

### Get security scan results for a manifest
```bash
go-quay get secscan info \
  --namespace myorg \
  --repository myrepo \
  --manifest sha256:abc123def456... \
  --token YOUR_TOKEN

# Without vulnerability details (faster)
go-quay get secscan info \
  -n myorg \
  -r myrepo \
  -m sha256:abc123def456... \
  --vulnerabilities=false \
  -t YOUR_TOKEN

# Wait for a terminal scan status (default interval: 3s, timeout: 5m)
go-quay get secscan info \
  -n myorg \
  -r myrepo \
  -m sha256:abc123def456... \
  --watch \
  --interval 3s \
  --watch-timeout 5m \
  -t YOUR_TOKEN
```

Use `--output table` for a one-row summary with feature count, vulnerability total, and counts by severity.
With `--watch`, polling starts immediately and continues at `--interval` until the status is terminal or `--watch-timeout` is reached. `scanned` and `unsupported` finish successfully; `failed` and timeout return a non-zero exit status. Without `--watch`, the command still makes one request.

**Scan Status Values:**
- `scanned`: Scan completed successfully, results available
- `queued`: Scan is queued and pending
- `scanning`: Scan is currently in progress
- `unsupported`: Image type is not supported for scanning
- `failed`: Scan failed

**Vulnerability Severity Levels:**
- `Critical`: Severe vulnerabilities requiring immediate attention
- `High`: Important vulnerabilities to address soon
- `Medium`: Moderate risk vulnerabilities
- `Low`: Minor vulnerabilities
- `Negligible`: Minimal impact vulnerabilities
- `Unknown`: Severity not determined

## Robot API

Manage user-level robot accounts for CI/CD automation.

### List all robot accounts
```bash
go-quay get robot list --token YOUR_TOKEN
```

### Get robot account details
```bash
go-quay get robot info --name deploybot --token YOUR_TOKEN
```

### Create a new robot account
```bash
go-quay create robot \
  --name mybot \
  --description "CI/CD automation robot" \
  --token YOUR_TOKEN
```

### Delete a robot account
```bash
go-quay delete robot --name oldbot --confirm --token YOUR_TOKEN
```

### Regenerate robot token
```bash
go-quay update robot --name deploybot --token YOUR_TOKEN
```

### Get robot permissions
```bash
go-quay get robot permissions --name deploybot --token YOUR_TOKEN
```

### Get robot federation config
```bash
go-quay get robot federation-get --name deploybot --token YOUR_TOKEN
```

### Create robot federation config
```bash
go-quay create robot-federation \
  --name deploybot \
  --issuer "https://token.actions.githubusercontent.com" \
  --subject "repo:org/repo:ref:refs/heads/main" \
  --token YOUR_TOKEN
```

### Delete robot federation config
```bash
go-quay delete robot-federation --name deploybot --token YOUR_TOKEN
```

## Search API

Search for repositories, users, organizations, and other entities.

### Search for repositories
```bash
go-quay get search repositories --query "nginx" --token YOUR_TOKEN
```

### Search all entity types
```bash
go-quay get search all --query "redhat" --token YOUR_TOKEN
```

## Team API

Manage teams within an organization.

### List teams in an organization
```bash
go-quay get team list --organization myorg --token YOUR_TOKEN
```

### Get team information
```bash
go-quay get team info --organization myorg --name developers --token YOUR_TOKEN
```

### Create a new team
```bash
go-quay create team \
  --organization myorg \
  --name developers \
  --description "Development team" \
  --role member \
  --token YOUR_TOKEN
```

### Update team settings
```bash
go-quay update team \
  --organization myorg \
  --name developers \
  --description "Updated description" \
  --role creator \
  --token YOUR_TOKEN
```

### Delete a team
```bash
go-quay delete team --organization myorg --name developers --confirm --token YOUR_TOKEN
```

### Manage team members
```bash
# List team members
go-quay get team members --organization myorg --name developers --token YOUR_TOKEN

# Add a member
go-quay create team-member --organization myorg --name developers --member username --token YOUR_TOKEN

# Remove a member
go-quay delete team-member --organization myorg --name developers --member username --confirm --token YOUR_TOKEN
```

### Manage team repository permissions
```bash
# List team repository permissions
go-quay get team permissions --organization myorg --name developers --token YOUR_TOKEN

# Set repository permission for a team
go-quay update team-repo-permission \
  --organization myorg \
  --name developers \
  --repository myrepo \
  --role write \
  --token YOUR_TOKEN

# Remove repository permission from a team
go-quay delete team-repo-permission \
  --organization myorg \
  --name developers \
  --repository myrepo \
  --confirm \
  --token YOUR_TOKEN
```

**Team Roles:**
- `member`: Inherits default permissions
- `creator`: Can create new repositories
- `admin`: Full administrative access

## User API

Manage your user account information and starred repositories.

### Get current user information
```bash
go-quay get user info --token YOUR_TOKEN
```

### List starred repositories
```bash
go-quay get user starred --token YOUR_TOKEN
```

### Star / unstar a repository
```bash
go-quay create star --namespace quay --repository quay --token YOUR_TOKEN
go-quay delete star --namespace quay --repository quay --token YOUR_TOKEN
```

### Look up a user by username
```bash
go-quay get user lookup --username johndoe --token YOUR_TOKEN
```

### Get user marketplace info
```bash
go-quay get user marketplace --token YOUR_TOKEN
```

## Organization API

Comprehensive management of organizations, teams, members, robots, and settings.

### Get organization information
```bash
go-quay get organization info --organization ORG_NAME --token YOUR_TOKEN
```

### List members
```bash
go-quay get organization members -o myorg -t YOUR_TOKEN
```

### List teams
```bash
go-quay list teams -o myorg -t YOUR_TOKEN
```

### Get specific team information
```bash
go-quay info team -o myorg --name TEAM_NAME -t YOUR_TOKEN
go-quay list team-members -o myorg --name TEAM_NAME -t YOUR_TOKEN
```

### Invite or cancel a team invitation
```bash
go-quay create invite -o myorg --name TEAM_NAME --email user@example.com -t YOUR_TOKEN
go-quay delete invite -o myorg --name TEAM_NAME --email user@example.com --confirm -t YOUR_TOKEN
```

The legacy `get organization teams`, `get organization team`, `get organization team-members`,
`get organization invite-member`, and `get organization cancel-invite` paths still work for one
release. They keep their `--team/-T` flag, print a deprecation notice, and forward to the same
implementation.

### List organization robot accounts
```bash
go-quay get organization robots -o myorg -t YOUR_TOKEN
```

### Create, update, delete organization
```bash
# Create
go-quay create organization -o neworg --email admin@example.com -t YOUR_TOKEN

# Update
go-quay update organization -o myorg --email newemail@example.com -t YOUR_TOKEN

# Delete
go-quay delete organization -o myorg --confirm -t YOUR_TOKEN
```

### Manage members
```bash
# Get specific member
go-quay get organization member -o myorg --member johndoe -t YOUR_TOKEN

# Add member
go-quay create org-member -o myorg --member johndoe -t YOUR_TOKEN

# Remove member
go-quay delete org-member -o myorg --member johndoe --confirm -t YOUR_TOKEN

# List collaborators
go-quay get organization collaborators -o myorg -t YOUR_TOKEN
```

### List organization repositories
```bash
go-quay get organization repositories -o myorg -t YOUR_TOKEN
```

### Organization robot accounts
```bash
# Get specific robot
go-quay get organization robot -o myorg --robot deploybot -t YOUR_TOKEN

# Create robot
go-quay create org-robot -o myorg --robot deploybot --description "CI bot" -t YOUR_TOKEN

# Delete robot
go-quay delete org-robot -o myorg --robot deploybot --confirm -t YOUR_TOKEN

# Regenerate robot token
go-quay update org-robot -o myorg --robot deploybot -t YOUR_TOKEN

# Get robot permissions
go-quay get organization robot-permissions -o myorg --robot deploybot -t YOUR_TOKEN

# Set robot repository permission
go-quay update org-robot-permission \
  -o myorg --robot deploybot --repository myrepo --role write -t YOUR_TOKEN

# Remove robot repository permission
go-quay delete org-robot-permission \
  -o myorg --robot deploybot --repository myrepo --confirm -t YOUR_TOKEN
```

### Organization robot federation
```bash
# Get federation config
go-quay get organization robot-federation-get -o myorg --robot deploybot -t YOUR_TOKEN

# Create federation config
go-quay create org-robot-federation \
  -o myorg --robot deploybot \
  --issuer "https://token.actions.githubusercontent.com" \
  --subject "repo:org/repo:ref:refs/heads/main" \
  -t YOUR_TOKEN

# Delete federation config
go-quay delete org-robot-federation -o myorg --robot deploybot -t YOUR_TOKEN
```

### Organization applications
```bash
# List applications
go-quay get organization applications -o myorg -t YOUR_TOKEN

# Get specific application
go-quay get organization application -o myorg --client-id CLIENT_ID -t YOUR_TOKEN

# Create application
go-quay create application \
  -o myorg --name "My App" --description "Description" \
  --application-uri "https://example.com" \
  --redirect-uri "https://example.com/callback" \
  -t YOUR_TOKEN

# Update application
go-quay update application \
  -o myorg --client-id CLIENT_ID --name "Updated App" \
  -t YOUR_TOKEN

# Delete application
go-quay delete application -o myorg --client-id CLIENT_ID --confirm -t YOUR_TOKEN

# Reset client secret
go-quay update application-secret -o myorg --client-id CLIENT_ID -t YOUR_TOKEN
```

### Organization marketplace
```bash
# Get marketplace info
go-quay get organization marketplace -o myorg -t YOUR_TOKEN

# Create subscription
go-quay create marketplace-subscription -o myorg --sku SKU_ID -t YOUR_TOKEN

# Delete subscription
go-quay delete marketplace-subscription \
  -o myorg --subscription-id SUB_ID --confirm -t YOUR_TOKEN

# Batch remove subscriptions
go-quay delete subscriptions \
  -o myorg --subscription-ids "id1,id2,id3" --confirm -t YOUR_TOKEN
```

### Organization proxy cache
```bash
# Get proxy cache config
go-quay get organization proxy-cache -o myorg -t YOUR_TOKEN

# Create proxy cache config
go-quay create proxy-cache \
  -o myorg --upstream-registry "docker.io" --expiration 86400 -t YOUR_TOKEN

# Delete proxy cache config
go-quay delete proxy-cache -o myorg --confirm -t YOUR_TOKEN
```

### Organization quota and auto-prune
```bash
# Get quota
go-quay get organization quota -o myorg -t YOUR_TOKEN

# Create quota
go-quay create quota -o myorg --limit-bytes 10737418240 -t YOUR_TOKEN

# Update quota
go-quay update quota -o myorg --limit-bytes 21474836480 -t YOUR_TOKEN

# Delete quota
go-quay delete quota -o myorg --confirm -t YOUR_TOKEN

# Get auto-prune policies
go-quay get organization auto-prune -o myorg -t YOUR_TOKEN

# Get specific auto-prune policy
go-quay get organization auto-prune-policy -o myorg --policy-uuid POLICY_UUID -t YOUR_TOKEN

# Create auto-prune policy
go-quay create auto-prune \
  -o myorg --method "number_of_tags" --value 10 --tag-pattern "dev-*" -t YOUR_TOKEN

# Update auto-prune policy
go-quay update auto-prune \
  -o myorg --policy-uuid POLICY_UUID --method "number_of_tags" --value 20 -t YOUR_TOKEN

# Delete auto-prune policy
go-quay delete auto-prune -o myorg --policy-uuid POLICY_UUID --confirm -t YOUR_TOKEN
```

### Team invitations
```bash
# Invite member to team via email
go-quay create invite -o myorg --team developers --email user@example.com -t YOUR_TOKEN

# Cancel team invitation
go-quay delete invite -o myorg --team developers --email user@example.com --confirm -t YOUR_TOKEN
```

## Discovery API

Get information about available API endpoints, versions, and entities.

### Get API discovery information
```bash
go-quay get discovery api --token YOUR_TOKEN
```

### Get registry capabilities
```bash
go-quay get discovery capabilities --token YOUR_TOKEN
```

### Get application info
```bash
go-quay get discovery app-info --client-id CLIENT_ID --token YOUR_TOKEN
```

### Search entities
```bash
go-quay get discovery entities \
  --prefix "user" \
  --include-orgs \
  --include-teams \
  --token YOUR_TOKEN
```

## Error API

Get details about specific error types returned by the Quay.io API.

```bash
go-quay get error --type invalid_token --token YOUR_TOKEN
```

## Messages API

Manage system-wide messages.

### List messages
```bash
go-quay get messages list --token YOUR_TOKEN
```

### Create a message
```bash
go-quay create message \
  --content "System maintenance scheduled" \
  --severity warning \
  --media-type text/plain \
  --token YOUR_TOKEN
```

## Prototype API

Manage default permission prototypes automatically applied to new repositories.

### List all prototypes
```bash
go-quay get prototype list --organization myorg --token YOUR_TOKEN
```

### Get prototype details
```bash
go-quay get prototype info --organization myorg --uuid PROTOTYPE_UUID --token YOUR_TOKEN
```

### Create a prototype
```bash
go-quay create prototype \
  --organization myorg \
  --delegate-name devteam \
  --delegate-kind team \
  --role write \
  --token YOUR_TOKEN
```

### Update a prototype
```bash
go-quay update prototype \
  --organization myorg \
  --uuid PROTOTYPE_UUID \
  --role admin \
  --token YOUR_TOKEN
```

### Delete a prototype
```bash
go-quay delete prototype \
  --organization myorg \
  --uuid PROTOTYPE_UUID \
  --confirm \
  --token YOUR_TOKEN
```

**Delegate Kinds:**
- `user`: A specific user account
- `team`: A team within the organization
- `robot`: A robot account

## RepoToken API (DEPRECATED)

> **Warning:** Repository tokens are deprecated. Use robot accounts instead.

### List repository tokens
```bash
go-quay get repotoken list \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --token YOUR_TOKEN
```

### Get token details
```bash
go-quay get repotoken info \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --code TOKEN_CODE \
  --token YOUR_TOKEN
```

### Create a token
```bash
go-quay create repotoken \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --name "CI Token" \
  --token YOUR_TOKEN
```

### Update a token
```bash
go-quay update repotoken \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --code TOKEN_CODE \
  --role write \
  --token YOUR_TOKEN
```

### Delete a token
```bash
go-quay delete repotoken \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --code TOKEN_CODE \
  --confirm \
  --token YOUR_TOKEN
```

## Mirror API

Configure a repository to pull tags from an external registry on a schedule.

### Get mirror configuration
```bash
go-quay info mirror \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --token YOUR_TOKEN

go-quay info mirror \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --output table \
  --token YOUR_TOKEN
```

The table shows the mirror's enabled setting, source, schedule, robot, and tag rule. These are configuration values, not live sync-run status. The [public Quay API discovery document](https://quay.io/api/v1/discovery) does not define a sync-now operation or live-run status endpoint, so this CLI reports the scheduled configuration only.

### Create mirror configuration
```bash
go-quay create mirror \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --external-ref docker.io/library/nginx \
  --robot-username myorg+mirrorbot \
  --sync-interval 86400 \
  --tag-rule ".*" \
  --token YOUR_TOKEN
```

### Update mirror configuration
```bash
go-quay update mirror \
  --namespace NAMESPACE \
  --repository REPOSITORY \
  --enabled \
  --sync-interval 3600 \
  --token YOUR_TOKEN
```
