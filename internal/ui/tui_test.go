package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/msaeedsaeedi/again/internal/domain"
	"github.com/muesli/termenv"
)

func TestAppendLogTimestampMatchesLineStyle(t *testing.T) {
	// lipgloss disables colors when stdout is not a terminal, so force a
	// profile that renders the styles we want to compare.
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })

	tests := []struct {
		name  string
		isErr bool
		style lipgloss.Style
	}{
		{name: "error line", isErr: true, style: styleFailure},
		{name: "normal line", style: styleDim},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewModel(&domain.RunConfig{Times: 1})
			m.appendLog(streamMsg{text: "line", isErr: tt.isErr, runID: 1})

			if got := len(m.runLogs[1]); got != 1 {
				t.Fatalf("got %d log entries, want 1", got)
			}

			entry := m.runLogs[1][0]
			wantTS := tt.style.Render("[" + entry.timestamp.Format("15:04:05") + "] ")
			if !strings.HasPrefix(entry.text, wantTS) {
				t.Errorf("timestamp style:\ngot:  %q\nwant prefix: %q", entry.text, wantTS)
			}
			if got, want := strings.TrimPrefix(entry.text, wantTS), tt.style.Render("line"); got != want {
				t.Errorf("line style:\ngot:  %q\nwant: %q", got, want)
			}
		})
	}
}
