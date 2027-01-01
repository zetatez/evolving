package ths

import (
	"os"
	"path/filepath"
	"strings"
	"os/exec"
	"regexp"
	"testing"
)

func TestScriptsAreCompleteShellCommands(t *testing.T) {
	scripts := map[string]string{
		"AsIsClientLoggedIn":      AsIsClientLoggedIn,
		"AsIsBrokerLoggedIn":      AsIsBrokerLoggedIn,
		"AsLoginClient":           AsLoginClient,
		"AsLoginBroker":           AsLoginBroker,
		"AsTransferBank2Broker":   AsTransferBank2Broker,
		"AsTransferBroker2Bank":   AsTransferBroker2Bank,
		"AsGetHoldingSharesStock": AsGetHoldingSharesStock,
		"AsGetIPO":                AsGetIPO,
		"AsGetAccountInfoSim":     AsGetAccountInfoSim,
		"AsIssuingEntrustSim":     AsIssuingEntrustSim,
		"AsGetCapitalDetailsSim":  AsGetCapitalDetailsSim,
	}
	for name, script := range scripts {
		if !strings.HasPrefix(script, "osascript -e '") || !strings.HasSuffix(script, "'") {
			t.Errorf("%s is not wrapped as osascript -e shell command", name)
		}
	}
}

func TestRunPassesShellCommandToShell(t *testing.T) {
	if _, err := os.Stat("/usr/bin/osascript"); err == nil {
		t.Skip("macOS has /usr/bin/osascript; redirect test uses a fake interpreter")
	}

	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	fake := filepath.Join(dir, "osascript")
	body := "#!/bin/sh\ntest \"$#\" = 2 || exit 42\ntest \"$1\" = \"-e\" || exit 43\nprintf '%s' \"$2\" > '" + strings.ReplaceAll(argsFile, "'", "'\\''") + "'\n"
	if err := os.WriteFile(fake, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", dir+":"+oldPath)

	script := AsLogoutClient
	if strings.Contains(script, "/usr/bin/osascript") {
		t.Fatalf("unexpected absolute path in script: %s", script)
	}

	out, err := Run(script)
	if err != nil {
		t.Fatalf("Run failed: %v (output %q)", err, out)
	}
	if out != "" {
		t.Fatalf("unexpected output %q", out)
	}

	data, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("reading args: %v", err)
	}
	if !strings.Contains(string(data), "on logoutClient()") {
		t.Fatalf("unexpected osascript arguments: %q", string(data))
	}
}

func TestCliclickUsesPathLookupInsteadOfHardcodedUsrLocal(t *testing.T) {
	cases := []struct {
		name         string
		script       string
		expectedArgs string
	}{
		{name: "AsLoginBroker", script: AsLoginBroker, expectedArgs: "c:10,20"},
		{name: "AsRevokeEntrustSim", script: AsRevokeEntrustSim, expectedArgs: "dc:10,20"},
	}

	re := regexp.MustCompile(`do shell script "(.*)" & po1 & "," & po2`)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Contains(tc.script, "/usr/local/bin/cliclick") {
				t.Fatalf("%s still hardcodes /usr/local/bin/cliclick", tc.name)
			}
			m := re.FindStringSubmatch(tc.script)
			if len(m) != 2 {
				t.Fatalf("%s missing expected do shell script cliclick invocation", tc.name)
			}

			// Unescape AppleScript double quotes inside the string literal.
			shellPrefix := strings.ReplaceAll(m[1], `\"`, `"`)
			if !strings.Contains(shellPrefix, "/opt/homebrew/bin:/usr/local/bin:$PATH") {
				t.Fatalf("%s shell prefix %q should prepend /opt/homebrew/bin:/usr/local/bin:$PATH", tc.name, shellPrefix)
			}

			dir := t.TempDir()
			outFile := filepath.Join(dir, "cliclick_args")
			fake := filepath.Join(dir, "cliclick")
			body := "#!/bin/sh\nprintf '%s' \"$1\" > '" + strings.ReplaceAll(outFile, "'", "'\\''") + "'\n"
			if err := os.WriteFile(fake, []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command("/bin/sh", "-c", shellPrefix+"10,20")
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("shell command failed: %v (output: %q)", err, string(out))
			}

			got, err := os.ReadFile(outFile)
			if err != nil {
				t.Fatalf("reading cliclick args: %v", err)
			}
			if string(got) != tc.expectedArgs {
				t.Fatalf("expected cliclick arg %q, got %q", tc.expectedArgs, string(got))
			}
		})
	}
}
