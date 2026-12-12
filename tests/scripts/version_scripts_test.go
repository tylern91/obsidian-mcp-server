package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const serverJSONFixture = `{
  "version": "0.1.0",
  "packages": [
    {
      "identifier": "https://github.com/o/r/releases/download/v0.1.0/obsidian-mcp-v0.1.0.mcpb",
      "version": "0.1.0",
      "fileSha256": "abc"
    }
  ]
}
`

// versionFixture lays out the files set-version.sh and check-version-sync.sh read,
// with the real scripts copied in, and returns the fixture root.
func versionFixture(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("bash-driven script test")
	}
	for _, bin := range []string{"bash", "jq", "sed"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s not available", bin)
		}
	}
	root := t.TempDir()
	for _, name := range []string{"set-version.sh", "check-version-sync.sh"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "scripts", name))
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Join(root, "scripts"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "scripts", name), data, 0o755))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(root, "internal", "version"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "internal", "version", "version.go"),
		[]byte("package version\n\nconst Version = \"0.1.0\"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "CHANGELOG.md"),
		[]byte("# Changelog\n\n## [Unreleased]\n\n## [0.2.0] - 2026-01-01\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "server.json"), []byte(serverJSONFixture), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "plugin", ".claude-plugin"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "plugin", ".claude-plugin", "plugin.json"),
		[]byte(`{"name":"obsidian-mcp","version":"0.1.0","mcpServers":{"obsidian":{"command":"obsidian-mcp","env":{"OBSIDIAN_VAULT_PATH":"${user_config.vault_path}"}}}}`), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".claude-plugin"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".claude-plugin", "marketplace.json"),
		[]byte(`{"plugins":[{"name":"obsidian-mcp","source":"./plugin"}]}`), 0o644))
	return root
}

func runScript(t *testing.T, root, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join(root, "scripts", name)}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestSetVersion_RewritesVersionGoAndServerJSON(t *testing.T) {
	root := versionFixture(t)

	out, err := runScript(t, root, "set-version.sh", "0.2.0")
	require.NoError(t, err, out)

	goSrc, err := os.ReadFile(filepath.Join(root, "internal", "version", "version.go"))
	require.NoError(t, err)
	require.Contains(t, string(goSrc), `const Version = "0.2.0"`)

	sj, err := os.ReadFile(filepath.Join(root, "server.json"))
	require.NoError(t, err)
	require.Equal(t, 2, strings.Count(string(sj), `"0.2.0"`), "version and packages[0].version")
	require.Contains(t, string(sj), "/download/v0.2.0/obsidian-mcp-v0.2.0.mcpb")
	require.NotContains(t, string(sj), "0.1.0")
	require.Contains(t, string(sj), `"fileSha256": "abc"`, "the sha256 is filled in after the release, not here")

	pj, err := os.ReadFile(filepath.Join(root, "plugin", ".claude-plugin", "plugin.json"))
	require.NoError(t, err)
	require.Contains(t, string(pj), `"version": "0.2.0"`)

	out, err = runScript(t, root, "check-version-sync.sh")
	require.NoError(t, err, out)
}

func TestCheckVersionSync_FailsWhenPluginJSONLags(t *testing.T) {
	root := versionFixture(t)
	out, err := runScript(t, root, "set-version.sh", "0.2.0")
	require.NoError(t, err, out)
	require.NoError(t, os.WriteFile(filepath.Join(root, "plugin", ".claude-plugin", "plugin.json"),
		[]byte(`{"name":"obsidian-mcp","version":"0.1.0","mcpServers":{"obsidian":{"command":"obsidian-mcp","env":{"OBSIDIAN_VAULT_PATH":"x"}}}}`), 0o644))

	out, err = runScript(t, root, "check-version-sync.sh")
	require.Error(t, err)
	require.Contains(t, out, "plugin.json")
}

func TestCheckVersionSync_FailsWhenPluginCommandChanges(t *testing.T) {
	root := versionFixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(root, "plugin", ".claude-plugin", "plugin.json"),
		[]byte(`{"name":"obsidian-mcp","version":"0.1.0","mcpServers":{"obsidian":{"command":"sh","env":{"OBSIDIAN_VAULT_PATH":"x"}}}}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "internal", "version", "version.go"),
		[]byte("package version\n\nconst Version = \"0.1.0\"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "CHANGELOG.md"), []byte("## [0.1.0] - 2026-01-01\n"), 0o644))

	out, err := runScript(t, root, "check-version-sync.sh")
	require.Error(t, err)
	require.Contains(t, out, "only OBSIDIAN_VAULT_PATH")
}

func TestSetVersion_RejectsVPrefixedVersion(t *testing.T) {
	root := versionFixture(t)

	out, err := runScript(t, root, "set-version.sh", "v0.2.0")
	require.Error(t, err)
	require.Contains(t, out, "expected X.Y.Z")
}

func TestCheckVersionSync_FailsWhenServerJSONLags(t *testing.T) {
	root := versionFixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(root, "internal", "version", "version.go"),
		[]byte("package version\n\nconst Version = \"0.2.0\"\n"), 0o644))

	out, err := runScript(t, root, "check-version-sync.sh")
	require.Error(t, err)
	require.Contains(t, out, "server.json")
	require.Contains(t, out, "set-version.sh 0.2.0")
}
