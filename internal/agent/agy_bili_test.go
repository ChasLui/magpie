package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

// agy takes its endpoint only from its environment, so its billion-context
// lane is magpie's switch, and magpie starts agy behind the prefix while
// the switch is on.
func TestAgyBili(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("CLOUD_CODE_URL", "")
	if err := provider.Save(provider.Provider{ID: "deepseek", Name: "DeepSeek", Chat: "https://api.deepseek.com/v1", Key: "k", Models: []string{"pro"}}); err != nil {
		t.Fatal(err)
	}
	a, err := Find("agy")
	if err != nil {
		t.Fatal(err)
	}
	if AgyBiliOn() {
		t.Fatal("bili on with no switch")
	}
	if err := a.Apply("model", "magpie/deepseek/pro"); err != nil {
		t.Fatal(err)
	}
	plain := []string{"GEMINI_API_KEY=" + gateway.TokenFor("agy"), "GOOGLE_GEMINI_BASE_URL=" + gateway.URL()}
	if s := a.Start(); !slices.Equal(s.Env, plain) {
		t.Fatalf("off: env %q", s.Env)
	}
	if err := SetAgyBili(true); err != nil {
		t.Fatal(err)
	}
	if !AgyBiliOn() {
		t.Fatal("bili off after switch")
	}
	prefixed := "GOOGLE_GEMINI_BASE_URL=" + BiliPrefix + gateway.URL()
	cloud := "CLOUD_CODE_URL=" + BiliPrefix + agyCloudCode
	if s := a.Start(); !slices.Equal(s.Env, []string{plain[0], prefixed, cloud}) {
		t.Fatalf("on: env %q", s.Env)
	}
	if l := a.Launch(); !strings.Contains(l, prefixed) || !strings.Contains(l, cloud) {
		t.Fatalf("launch: %q", l)
	}
	// the user's own Cloud Code address is theirs
	t.Setenv("CLOUD_CODE_URL", "http://127.0.0.1:9/own")
	if s := a.Start(); !slices.Equal(s.Env, []string{plain[0], prefixed}) {
		t.Fatalf("own Cloud Code URL: env %q", s.Env)
	}
	if l := a.Launch(); strings.Contains(l, cloud) || !strings.Contains(l, prefixed) {
		t.Fatalf("own Cloud Code URL: launch %q", l)
	}
	t.Setenv("CLOUD_CODE_URL", "")
	if err := SetAgyBili(false); err != nil {
		t.Fatal(err)
	}
	if AgyBiliOn() || !slices.Equal(a.Start().Env, plain) {
		t.Fatalf("off again: %q", a.Start().Env)
	}
	if _, err := os.Stat(agyBiliFile()); !os.IsNotExist(err) {
		t.Fatalf("switch file left: %v", err)
	}
}
