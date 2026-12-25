package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/settings"
)

// BiliOrigin is where bili start listens: 8787, the port bili keeps for
// it (its lanes take 18787 and up). BiliPrefix is what goes before an
// address bili folds; the library's URL lanes and agy share them.
const (
	BiliOrigin = "http://127.0.0.1:8787"
	BiliPrefix = BiliOrigin + "/bili/"
)

// agyCloudCode is the Cloud Code address agy asks on a Google sign-in.
const agyCloudCode = "https://daily-cloudcode-pa.googleapis.com"

// agyBiliFile keeps whether agy goes through bili. agy takes its
// endpoint only from its environment (GOOGLE_GEMINI_BASE_URL and
// CLOUD_CODE_URL; no .env file), so magpie can't mark agy's own files as
// the URL lanes of other agents do; it puts the prefix in the
// environment when it starts agy (`magpie agy run`).
func agyBiliFile() string {
	return filepath.Join(settings.Dir(), "bili-agy.json")
}

// agyBiliState is what agyBiliFile holds.
type agyBiliState struct {
	On bool `json:"on"`
}

// AgyBiliOn says whether agy goes through bili's /bili/ prefix. A
// missing or unreadable file is off.
func AgyBiliOn() bool {
	b, err := os.ReadFile(agyBiliFile())
	if err != nil {
		return false
	}
	var s agyBiliState
	if json.Unmarshal(b, &s) != nil {
		return false
	}
	return s.On
}

// SetAgyBili turns agy's billion-context lane on or off.
func SetAgyBili(on bool) error {
	if !on {
		if err := os.Remove(agyBiliFile()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(agyBiliFile()), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(agyBiliState{On: true})
	if err != nil {
		return err
	}
	return edit.WriteAtomic(agyBiliFile(), b)
}
