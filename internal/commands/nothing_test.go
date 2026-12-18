package commands

import (
	"strings"
	"testing"

	"github.com/be-sandaa/coucou/internal/settings"
)

func TestNothingToPlay(t *testing.T) {
	tests := []struct {
		name   string
		mode   settings.NSFW
		loaded int
		want   string
	}{
		{"empty registry", settings.NSFWRestricted, 0, "nothing to play"},
		{"all 18+, restricted", settings.NSFWRestricted, 2, "Age-restrict"},
		{"all 18+, off", settings.NSFWOff, 2, "turned them off"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nothingToPlay(tt.mode, tt.loaded).Description; !strings.Contains(got, tt.want) {
				t.Errorf("nothingToPlay(%q, %d) = %q, want it to contain %q", tt.mode, tt.loaded, got, tt.want)
			}
		})
	}
}
