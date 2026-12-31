// SPDX-License-Identifier: MIT

package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// findUp walks up from the working directory (under Bazel, the runfiles
// directory) until rel exists.
func findUp(t *testing.T, rel string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		p := filepath.Join(dir, rel)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("%s not found above the working directory (Bazel: is it in the test's data?)", rel)
		}
		dir = parent
	}
}

// TestCMP2_CIRunsEveryRequiredStep checks that ci.sh still runs each step
// CMP-2 names: SPDX headers, genericity, licenses, Gazelle, bazel build and
// bazel test. A step is a line that starts with the command.
func TestCMP2_CIRunsEveryRequiredStep(t *testing.T) {
	raw, err := os.ReadFile(findUp(t, "ci.sh"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(string(raw), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	steps := []struct{ name, prefix string }{
		{"SPDX check", "bash tools/check_spdx.sh"},
		{"genericity check", "bash tools/check_core_generic.sh"},
		{"license check", "bash tools/check_licenses.sh"},
		{"Gazelle check", "bazel run //:gazelle -- update -mode=diff"},
		{"bazel build //...", "bazel build //..."},
		{"bazel test //...", "bazel test //..."},
	}
	for _, s := range steps {
		found := false
		for _, l := range lines {
			if strings.HasPrefix(l, s.prefix) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("ci.sh has no step for the %s (expected a line starting %q)", s.name, s.prefix)
		}
	}
}

// TestCoreGenericRule5RefusesTheSampleForm runs the genericity check on a
// small tree: a core file that carries a field of the owner's sample
// deployment form fails it, as a key, a label or a Go name; the same text
// outside core, and the neutral keys inside it, pass.
func TestCoreGenericRule5RefusesTheSampleForm(t *testing.T) {
	script, err := os.ReadFile(findUp(t, "tools/check_core_generic.sh"))
	if err != nil {
		t.Fatal(err)
	}
	run := func(path, text string) (string, error) {
		t.Helper()
		root := t.TempDir()
		for p, b := range map[string][]byte{"tools/check_core_generic.sh": script, path: []byte(text + "\n")} {
			if err := os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, p), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		out, err := exec.Command("bash", filepath.Join(root, "tools/check_core_generic.sh")).CombinedOutput()
		return string(out), err
	}
	for _, name := range []string{"installer_build", "product_build", "form_factor", "installer_password",
		"product_password", "node_count", "storage_profile", "Installer build", "NodeCount"} {
		for _, dir := range []string{"internal/x", "pkg/hourglass", "pkg/hourglasstest"} {
			if out, err := run(dir+"/form.json", name); err == nil || !strings.Contains(out, dir+"/form.json:1: rule5: "+name) {
				t.Errorf("%q in %s: %v, %s", name, dir, err, out)
			}
		}
		if out, err := run("e2e/form.json", name); err != nil {
			t.Errorf("%q outside core: %v, %s", name, err, out)
		}
	}
	if out, err := run("internal/x/form.json", "channel build replicas access_code keep_logs"); err != nil {
		t.Errorf("the neutral keys: %v, %s", err, out)
	}
}
