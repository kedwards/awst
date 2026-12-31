package creds

import (
	"fmt"
	"strings"
)

type Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Region          string
}

// Shell selects the syntax FormatExports emits.
type Shell string

const (
	ShellPosix      Shell = "posix"      // export X="Y"  — eval "$(awst creds use dev)"
	ShellFish       Shell = "fish"       // set -gx X 'Y' — awst creds use dev --shell fish | source
	ShellPowerShell Shell = "powershell" // $env:X = 'Y'  — awst creds use dev | iex
)

// ParseShell validates a --shell value.
func ParseShell(s string) (Shell, error) {
	switch Shell(s) {
	case ShellPosix:
		return ShellPosix, nil
	case ShellFish:
		return ShellFish, nil
	case ShellPowerShell:
		return ShellPowerShell, nil
	default:
		return "", fmt.Errorf("unknown shell %q (want posix, fish, or powershell)", s)
	}
}

// FormatExports returns shell statements that set the credential env vars
// for the given shell. posix output is consumed via eval "$(...)";
// powershell output via `... | iex`.
func FormatExports(profile string, c Credentials, shell Shell) string {
	vars := [][2]string{
		{"AWS_ACCESS_KEY_ID", c.AccessKeyID},
		{"AWS_SECRET_ACCESS_KEY", c.SecretAccessKey},
		{"AWS_SESSION_TOKEN", c.SessionToken},
	}
	if c.Region != "" {
		// Export both: AWS_REGION (SDK v2 / CLI v2 preferred) and
		// AWS_DEFAULT_REGION (older tools / boto / CLI v1).
		vars = append(vars, [2]string{"AWS_REGION", c.Region})
		vars = append(vars, [2]string{"AWS_DEFAULT_REGION", c.Region})
	}
	vars = append(vars, [2]string{"AWS_PROFILE", profile})

	var b strings.Builder
	for _, kv := range vars {
		switch shell {
		case ShellPowerShell:
			fmt.Fprintf(&b, "$env:%s = %s\n", kv[0], psQuote(kv[1]))
		case ShellFish:
			fmt.Fprintf(&b, "set -gx %s %s\n", kv[0], fishQuote(kv[1]))
		default:
			fmt.Fprintf(&b, "export %s=%s\n", kv[0], posixQuote(kv[1]))
		}
	}
	return b.String()
}

// awstEnvVars are the environment variables awst sets on login. FormatUnset
// clears exactly these — no more, no less.
var awstEnvVars = []string{
	"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN",
	"AWS_REGION", "AWS_DEFAULT_REGION", "AWS_PROFILE",
}

// FormatUnset returns shell statements that clear the credential env vars awst
// sets on login. Consumed the same way as FormatExports: eval "$(...)" for
// posix, `... | iex` for PowerShell.
func FormatUnset(shell Shell) string {
	if shell == ShellPowerShell {
		var b strings.Builder
		for _, v := range awstEnvVars {
			fmt.Fprintf(&b, "Remove-Item Env:%s -ErrorAction SilentlyContinue\n", v)
		}
		return b.String()
	}
	if shell == ShellFish {
		var b strings.Builder
		for _, v := range awstEnvVars {
			fmt.Fprintf(&b, "set -e %s\n", v)
		}
		return b.String()
	}
	return "unset " + strings.Join(awstEnvVars, " ") + "\n"
}

var (
	posixEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`")
	fishEscaper  = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	psEscaper    = strings.NewReplacer("'", "''",
		"\u2018", "\u2018\u2018", "\u2019", "\u2019\u2019",
		"\u201a", "\u201a\u201a", "\u201b", "\u201b\u201b")
)

// posixQuote double-quotes a value for POSIX shells, escaping the characters
// that stay special inside double quotes. Go's %q is not a substitute: it
// leaves '$' and backticks live, so eval would expand or execute them.
func posixQuote(v string) string {
	return `"` + posixEscaper.Replace(v) + `"`
}

// psQuote single-quotes a value for PowerShell. Single quotes are literal
// (no interpolation, so a '$' in a token is safe); an embedded single quote
// is escaped by doubling it. PowerShell also accepts the typographic quotes
// U+2018-U+201B as delimiters, so those are doubled too.
func psQuote(v string) string {
	return "'" + psEscaper.Replace(v) + "'"
}

// fishQuote single-quotes a value for fish. Backslash and single quote are
// the only special characters there; both are backslash-escaped.
func fishQuote(v string) string {
	return "'" + fishEscaper.Replace(v) + "'"
}
