package console

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeExt(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "extensions.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestExtensionInFile(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "awst containers present and active (matched by id)",
			body: `{"addons":[{"active":true,"id":"awst-containers@kedwards.github.io","defaultLocale":{"name":"awst Containers"}}]}`,
			want: true,
		},
		{
			name: "awst containers inactive is ignored",
			body: `{"addons":[{"active":false,"id":"awst-containers@kedwards.github.io","defaultLocale":{"name":"awst Containers"}}]}`,
			want: false,
		},
		{
			name: "granted containers present and active (transitional fallback)",
			body: `{"addons":[{"active":true,"defaultLocale":{"name":"Granted Containers"}}]}`,
			want: true,
		},
		{
			name: "case-insensitive match",
			body: `{"addons":[{"active":true,"defaultLocale":{"name":"granted containers"}}]}`,
			want: true,
		},
		{
			name: "inactive is ignored",
			body: `{"addons":[{"active":false,"defaultLocale":{"name":"Granted Containers"}}]}`,
			want: false,
		},
		{
			name: "unrelated extension",
			body: `{"addons":[{"active":true,"defaultLocale":{"name":"AWS SSO Containers"}}]}`,
			want: false,
		},
		{
			name: "no addons",
			body: `{"addons":[]}`,
			want: false,
		},
		{
			name: "malformed json",
			body: `{not json`,
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extensionInFile(writeExt(t, tc.body)); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Firefox on Linux is often packaged as a snap or flatpak, which keep profiles
// outside ~/.mozilla. Detection must find the extension in those locations too.
func TestContainerExtensionInstalled_LinuxPackagedProfiles(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("linux-only profile locations")
	}
	body := `{"addons":[{"active":true,"id":"awst-containers@kedwards.github.io"}]}`
	for _, rel := range []string{
		".mozilla/firefox/abc.default",
		"snap/firefox/common/.mozilla/firefox/abc.default",
		".var/app/org.mozilla.firefox/.mozilla/firefox/abc.default",
		".config/mozilla/firefox/abc.default",
	} {
		t.Run(rel, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			dir := filepath.Join(home, rel)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "extensions.json"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if !ContainerExtensionInstalled() {
				t.Fatalf("extension under ~/%s not detected", rel)
			}
		})
	}
}

func TestExtensionInFile_MissingFile(t *testing.T) {
	if extensionInFile(filepath.Join(t.TempDir(), "nope.json")) {
		t.Fatal("missing file should report not-installed")
	}
}
