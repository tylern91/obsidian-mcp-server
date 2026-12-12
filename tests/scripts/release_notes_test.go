package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The release archives hold the binary inside a top-level directory named after the
// archive, so every install line in the notes must read it from that directory.
func TestBuildReleaseNotes_InstallCommandsUseArchiveDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash-driven script test")
	}
	for _, bin := range []string{"bash", "awk"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s not available", bin)
		}
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "build-release-notes.sh"))
	require.NoError(t, err)
	changelog := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(changelog,
		[]byte("# Changelog\n\n## [Unreleased]\n\n## [0.2.0] - 2026-01-01\n\n### Added\n\n- A thing.\n"), 0o644))

	cmd := exec.Command("bash", script, "v0.2.0", "minor", "false", "--from-existing", "--prev", "v0.1.0")
	cmd.Env = append(os.Environ(), "CHANGELOG="+changelog, "REPO_SLUG=o/r")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	tarRe := regexp.MustCompile(`^tar -xf (obsidian-mcp-\S+)\.tar\.gz$`)
	installRe := regexp.MustCompile(`^install -m 0755 (\S+) `)
	lines := strings.Split(string(out), "\n")
	checked := 0
	for i, line := range lines {
		m := tarRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		require.Less(t, i+1, len(lines))
		im := installRe.FindStringSubmatch(lines[i+1])
		require.NotNil(t, im, "no install line after %q", line)
		require.Equal(t, m[1]+"/obsidian-mcp", im[1])
		checked++
	}
	require.Equal(t, 4, checked, "expected four tar/install pairs in:\n%s", out)
}
