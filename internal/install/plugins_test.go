package install

import (
	"slices"
	"testing"
)

func TestPlugins(t *testing.T) {
	const claudeUpdate = "claude plugin marketplace update"
	const codexUpgrade = "codex plugin marketplace upgrade"
	tests := []struct {
		name      string
		claude    bool
		fail      bool
		wantCalls []string
		wantOut   string
	}{
		{"both installed", true, false, []string{claudeUpdate, codexUpgrade}, "ok       claude marketplaces\nok       codex marketplaces\n"},
		{"Claude missing", false, false, []string{codexUpgrade}, "skipped  claude marketplaces: claude not installed\nok       codex marketplaces\n"},
		{"Claude update fails", true, true, []string{claudeUpdate, codexUpgrade}, "warn     claude marketplaces: update failed\nok       codex marketplaces\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GIT_CONFIG_COUNT", "1")
			u, e := newUI(t, false)
			if tt.claude {
				e.Fake.Succeed("claude")
			}
			if tt.fail {
				e.Fake.Fail("claude", "")
			}
			e.Fake.Succeed("codex")

			if err := Plugins(t.Context(), u); err != nil {
				t.Fatal(err)
			}
			if got := e.Fake.Lines(); !slices.Equal(got, tt.wantCalls) {
				t.Fatalf("calls = %v, want %v", got, tt.wantCalls)
			}
			if got := e.Out.String(); got != tt.wantOut {
				t.Errorf("output = %q, want %q", got, tt.wantOut)
			}
			calls := e.Fake.Calls()
			wantEnv := []string{"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_1=advice.detachedHead", "GIT_CONFIG_VALUE_1=false"}
			if got := calls[len(calls)-1].Env; !slices.Equal(got, wantEnv) {
				t.Errorf("Codex environment = %v, want %v", got, wantEnv)
			}
		})
	}
}
