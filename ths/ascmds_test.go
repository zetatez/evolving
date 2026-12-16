package ths

import (
	"os"
	"path/filepath"
	"strings"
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
