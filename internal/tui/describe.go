package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/libliflin/yalazysops/internal/desc"
	"github.com/libliflin/yalazysops/internal/tree"
)

// detailPanel renders the upper panel describing the node under the cursor:
// its full path, its (plaintext, non-secret) description, and — for a leaf —
// the sha256 fingerprint of its value (a screen-safe "did it change?" signal
// that used to clutter every row). Branches show a member count instead.
func (m Model) detailPanel() string {
	title := titleStyle.Render(" " + m.file + " ")
	n := m.currentNode()
	if n == nil {
		return title
	}

	var lines []string
	lines = append(lines, panelKeyStyle.Render(n.Path.Display()))

	if d := m.descs[n.Path.Display()]; d != "" {
		lines = append(lines, descStyle.Render(d))
	} else {
		lines = append(lines, dimStyle.Render("(no description — press E to add)"))
	}

	if n.IsLeaf() {
		if m.peekKey == n.Path.Display() && m.peekStr != "" {
			lines = append(lines, peekStyle.Render("peek: "+m.peekStr))
		} else {
			lines = append(lines, fingerprintStyle.Render("sha256:"+n.Fingerprint+"…"))
		}
	} else {
		lines = append(lines, dimStyle.Render(fmt.Sprintf("branch · %d member(s)", len(n.Children))))
	}

	return title + "\n" + borderStyle.Render(strings.Join(lines, "\n"))
}

// startEditDesc opens the (unmasked) description editor for the current node.
// Descriptions are non-secret, so — unlike value edit — there's no masking and
// no confirm step; Enter saves straight to the plaintext sidecar.
func (m Model) startEditDesc(n *tree.Node) (tea.Model, tea.Cmd) {
	if n == nil {
		return m, nil
	}
	m.view = viewEditDesc
	m.editPath = n.Path
	m.inputView = newInput(false, "description")
	m.inputView.SetValue(m.descs[n.Path.Display()])
	return m, m.inputView.Focus()
}

// handleEditDescKey routes keys while editing a description.
func (m Model) handleEditDescKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.inputView.Reset()
		m.view = viewList
		return m, nil
	case "enter":
		if m.descs == nil {
			m.descs = map[string]string{}
		}
		key := m.editPath.Display()
		m.descs[key] = strings.TrimSpace(m.inputView.Value())
		m.inputView.Reset()
		m.view = viewList
		if err := desc.Save(m.file, m.descs); err != nil {
			m.setError(fmt.Sprintf("save description failed: %v", err))
			return m, clearStatusAfter(6e9)
		}
		m.setStatus(fmt.Sprintf("✓ Description saved for %s", key))
		return m, clearStatusAfter(4e9)
	}
	var cmd tea.Cmd
	m.inputView, cmd = m.inputView.Update(msg)
	return m, cmd
}

func (m Model) viewEditDescRender() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(" Describe " + m.editPath.Display() + " "))
	b.WriteString("\n\n")
	body := "Description: " + m.inputView.View()
	body += "\n\n" + helpStyle.Render("[enter] save   [esc] cancel   (non-secret; stored in the .desc.yaml sidecar)")
	b.WriteString(borderStyle.Render(body))
	if m.status != "" {
		b.WriteString("\n")
		if m.statusErr {
			b.WriteString(errorStyle.Render(m.status))
		} else {
			b.WriteString(statusStyle.Render(m.status))
		}
	}
	return b.String()
}
