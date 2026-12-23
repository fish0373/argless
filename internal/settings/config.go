package settings

import (
	"fmt"
	"os"
)

type Config struct {
	Interactive    bool   `yaml:"-"`
	ExplainCommand bool   `yaml:"explainCommand"`
	CommandColor   string `yaml:"commandColor"`
	Debug          Debug  `yaml:"debug"`
	Provider       string `yaml:"provider"`
	Model          string `yaml:"model"`
	APIKey         string `yaml:"apiKey"`
	Mode           string `yaml:"mode"`
}

type Debug struct {
	Enabled  bool  `yaml:"enabled"`
	Requests *bool `yaml:"requests,omitempty"`
	Prompt   bool  `yaml:"prompt"`
}

func (d Debug) Log(format string, args ...any) {
	if d.Enabled {
		fmt.Fprintf(os.Stderr, "[debug] "+format+"\n", args...)
	}
}

// Older configurations logged request metadata whenever debug was enabled.
func (d Debug) LogRequests() bool { return d.Requests == nil || *d.Requests }

func (d Debug) RequestLog(format string, args ...any) {
	if d.LogRequests() {
		d.Log(format, args...)
	}
}

type Plugin struct {
	Usage    string   `yaml:"usage"`
	HelpArgs []string `yaml:"helpArgs"`
}
