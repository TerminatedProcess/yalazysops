package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/libliflin/yalazysops/internal/tree"
)

// peekTTL is how long a stored-value partial peek stays on screen before it is
// force-cleared from the model.
const peekTTL = 15 * time.Second

// partialPeek renders bytes as "first5…last5  (N chars)" so a value can be
// verified without exposing the whole secret. Values of 12 chars or fewer are
// fully masked (only a length hint) — showing both ends would give too much of
// a short secret away.
func partialPeek(b []byte) string {
	r := []rune(string(b))
	n := len(r)
	if n == 0 {
		return "(empty)"
	}
	if n <= 12 {
		return strings.Repeat("•", n) + fmt.Sprintf("  (%d chars)", n)
	}
	return string(r[:5]) + "…" + string(r[n-5:]) + fmt.Sprintf("  (%d chars)", n)
}

// startPeek extracts the current leaf's value and shows a partial peek in the
// detail panel — an opt-in softening of the screen-safe default. Only the ~10
// visible characters ever survive: the full plaintext buffer is wiped the
// instant the peek string is built (see the "peek" branch in Update). The peek
// auto-hides when you navigate away and is force-cleared after peekTTL.
func (m Model) startPeek(n *tree.Node) (tea.Model, tea.Cmd) {
	if n == nil || !n.IsLeaf() {
		m.setError("Can only peek leaf values")
		return m, clearStatusAfter(3 * time.Second)
	}
	m.setStatus(fmt.Sprintf("Peeking %s…", n.Path.Display()))
	return m, extractCmd(m.sops, m.file, n.Path, "peek")
}

type clearPeekMsg struct{}

func clearPeekAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return clearPeekMsg{} })
}

// peekLine returns the partial-peek line for the value currently being entered
// in an edit/new flow — shown only after the user toggles peek (ctrl+r) on a
// masked field. Empty otherwise (including for the unmasked key-name step).
func (m Model) peekLine() string {
	if !m.peekInput || !m.inputView.Masked() {
		return ""
	}
	return "\n  " + peekStyle.Render("peek: "+partialPeek([]byte(m.inputView.Value())))
}
