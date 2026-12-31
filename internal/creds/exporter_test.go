package creds

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatExports_Posix(t *testing.T) {
	out := FormatExports("dev", Credentials{
		AccessKeyID:     "AKIA1",
		SecretAccessKey: "secret",
		SessionToken:    "token",
	}, ShellPosix)

	require.Contains(t, out, `export AWS_ACCESS_KEY_ID="AKIA1"`+"\n")
	require.Contains(t, out, `export AWS_SECRET_ACCESS_KEY="secret"`+"\n")
	require.Contains(t, out, `export AWS_SESSION_TOKEN="token"`+"\n")
	require.Contains(t, out, `export AWS_PROFILE="dev"`+"\n")
}

func TestFormatExports_PowerShell(t *testing.T) {
	out := FormatExports("dev", Credentials{
		AccessKeyID:     "AKIA1",
		SecretAccessKey: "secret",
		SessionToken:    "token",
		Region:          "us-east-1",
	}, ShellPowerShell)

	require.Contains(t, out, `$env:AWS_ACCESS_KEY_ID = 'AKIA1'`+"\n")
	require.Contains(t, out, `$env:AWS_SECRET_ACCESS_KEY = 'secret'`+"\n")
	require.Contains(t, out, `$env:AWS_SESSION_TOKEN = 'token'`+"\n")
	require.Contains(t, out, `$env:AWS_REGION = 'us-east-1'`+"\n")
	require.Contains(t, out, `$env:AWS_PROFILE = 'dev'`+"\n")
	require.NotContains(t, out, "export ")
}

func TestFormatExports_Fish(t *testing.T) {
	out := FormatExports("dev", Credentials{
		AccessKeyID:     "AKIA1",
		SecretAccessKey: "secret",
		SessionToken:    "token",
		Region:          "us-east-1",
	}, ShellFish)

	require.Contains(t, out, `set -gx AWS_ACCESS_KEY_ID 'AKIA1'`+"\n")
	require.Contains(t, out, `set -gx AWS_SECRET_ACCESS_KEY 'secret'`+"\n")
	require.Contains(t, out, `set -gx AWS_SESSION_TOKEN 'token'`+"\n")
	require.Contains(t, out, `set -gx AWS_REGION 'us-east-1'`+"\n")
	require.Contains(t, out, `set -gx AWS_PROFILE 'dev'`+"\n")
	require.NotContains(t, out, "export ")
}

func TestFormatExports_PowerShellEscapesSingleQuote(t *testing.T) {
	out := FormatExports("dev", Credentials{
		AccessKeyID:     "AK",
		SecretAccessKey: "ab'cd", // embedded single quote → doubled
		SessionToken:    "t",
	}, ShellPowerShell)

	require.Contains(t, out, `$env:AWS_SECRET_ACCESS_KEY = 'ab''cd'`+"\n")
}

// The output is eval'd, so a value must reach the environment verbatim and
// never be expanded or executed. Checked against a real sh.
func TestFormatExports_PosixValuesSurviveEval(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not on PATH")
	}
	for name, value := range map[string]string{
		"command substitution": `a$(echo RAN)b`,
		"backticks":            "a`echo RAN`b",
		"variable":             `a${HOME}b$HOME`,
		"double quote":         `a"; echo RAN; "b`,
		"backslash":            `a\b\$(echo RAN)\`,
		"single quote":         `a'b`,
		"newline and tab":      "a\nb\tc",
		"non-ascii":            "caf\u00e9\u200b",
	} {
		t.Run(name, func(t *testing.T) {
			exports := FormatExports(value, Credentials{SecretAccessKey: value}, ShellPosix)
			script := `eval "$1"; printf '%s|%s' "$AWS_PROFILE" "$AWS_SECRET_ACCESS_KEY"`
			out, err := exec.Command(sh, "-c", script, "sh", exports).CombinedOutput()
			require.NoError(t, err, string(out))
			require.Equal(t, value+"|"+value, string(out))
		})
	}
}

func TestFormatExports_FishEscapesBackslashAndQuote(t *testing.T) {
	// An unescaped backslash would escape the quote's own escape, closing the
	// string and running what follows.
	out := FormatExports(`a\'; echo RAN; '`, Credentials{}, ShellFish)
	require.Contains(t, out, `set -gx AWS_PROFILE 'a\\\'; echo RAN; \''`+"\n")
}

func TestFormatExports_PowerShellEscapesTypographicQuotes(t *testing.T) {
	// PowerShell accepts U+2018-U+201B as single-quote delimiters.
	for _, q := range []string{"\u2018", "\u2019", "\u201a", "\u201b"} {
		out := FormatExports("a"+q+"b", Credentials{}, ShellPowerShell)
		require.Contains(t, out, "$env:AWS_PROFILE = 'a"+q+q+"b'\n")
	}
}

func TestFormatExports_PreservesEqualsInTokens(t *testing.T) {
	// SSO session tokens are base64 and frequently contain '=' padding.
	tokenWithEquals := "IQoJb3JpZ2luX2VjE==paddingABC=="

	out := FormatExports("dev", Credentials{
		AccessKeyID:     "AKIA1",
		SecretAccessKey: "s",
		SessionToken:    tokenWithEquals,
	}, ShellPosix)

	require.Contains(t, out, `export AWS_SESSION_TOKEN="`+tokenWithEquals+`"`+"\n")
}

func TestFormatExports_DropsAKSKSTShorthand(t *testing.T) {
	for _, shell := range []Shell{ShellPosix, ShellFish, ShellPowerShell} {
		out := FormatExports("dev", Credentials{AccessKeyID: "AKIA1", SecretAccessKey: "s", SessionToken: "t"}, shell)
		require.NotRegexp(t, `(?m)(export |\$env:|set -gx )(AK|SK|ST)\b`, out, "shorthand should be gone (%s)", shell)
	}
}

func TestFormatExports_OmitsRegionWhenEmpty(t *testing.T) {
	out := FormatExports("dev", Credentials{AccessKeyID: "AKIA1", SecretAccessKey: "s", SessionToken: "t"}, ShellPosix)
	require.False(t, strings.Contains(out, "AWS_REGION"))
}

func TestFormatExports_IncludesRegionWhenSet(t *testing.T) {
	out := FormatExports("dev", Credentials{
		AccessKeyID:     "AKIA1",
		SecretAccessKey: "s",
		SessionToken:    "t",
		Region:          "us-east-1",
	}, ShellPosix)
	require.Contains(t, out, `export AWS_REGION="us-east-1"`+"\n")
	require.Contains(t, out, `export AWS_DEFAULT_REGION="us-east-1"`+"\n")
}

func TestFormatUnset_Posix(t *testing.T) {
	out := FormatUnset(ShellPosix)
	require.True(t, strings.HasPrefix(out, "unset "))
	for _, v := range awstEnvVars {
		require.Contains(t, out, v)
	}
	// A single unset line keeps it to one eval'able statement.
	require.Equal(t, 1, strings.Count(strings.TrimSpace(out), "\n")+1)
}

func TestFormatUnset_PowerShell(t *testing.T) {
	out := FormatUnset(ShellPowerShell)
	for _, v := range awstEnvVars {
		require.Contains(t, out, "Remove-Item Env:"+v+" -ErrorAction SilentlyContinue")
	}
}

func TestFormatUnset_Fish(t *testing.T) {
	out := FormatUnset(ShellFish)
	for _, v := range awstEnvVars {
		require.Contains(t, out, "set -e "+v+"\n")
	}
}

func TestParseShell(t *testing.T) {
	for _, in := range []string{"posix", "fish", "powershell"} {
		got, err := ParseShell(in)
		require.NoError(t, err)
		require.Equal(t, Shell(in), got)
	}
	_, err := ParseShell("cmd")
	require.Error(t, err)
}
