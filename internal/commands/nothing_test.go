package commands

import (
	"strings"
	"testing"

	"github.com/be-sandaa/coucou/internal/settings"
)

func TestNothingToPlay(t *testing.T) {
	tests := []struct {
		name             string
		mode             settings.NSFW
		playable, loaded int
		want             string
	}{
		{"empty registry", settings.NSFWRestricted, 0, 0, "nothing to play"},
		{"all 18+, restricted", settings.NSFWRestricted, 0, 2, "Age-restrict"},
		{"all 18+, off", settings.NSFWOff, 0, 2, "turned them off"},
		{"wrong name", settings.NSFWRestricted, 1, 2, "autocomplete"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nothingToPlay(tt.mode, tt.playable, tt.loaded).Description; !strings.Contains(got, tt.want) {
				t.Errorf("nothingToPlay(%q, %d, %d) = %q, want it to contain %q", tt.mode, tt.playable, tt.loaded, got, tt.want)
			}
		})
	}
}
