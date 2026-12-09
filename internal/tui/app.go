// Package tui is the terminal UI behind `noot tui`: a Bubble Tea program with
// one tab per view (search, journal, agenda, reminders) over the app use cases.
package tui

import (
	"fmt"
	"strings"

	"github.com/amavis442/noot/internal/tui/kit"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// chromeHeight is the number of lines around the active view: the tab bar,
// the divider under it and the help line.
const chromeHeight = 3

// Model is the root model: a tab bar over the active view.
type Model struct {
	vault  string // registered vault name, "" when unregistered
	views  []kit.View
	active int
	width  int
	height int
	notice error // shown on the help line until the next key
	help   bool  // the ? overlay with every key is open
	form   Form  // the new-note form; nil when there is none
}

// Form is a form the root opens over the active view, such as the new-note
// form. While it is open it has the keyboard and replaces the view.
type Form interface {
	kit.View
	Open()
}

// New returns the root model showing views as tabs, the first one active.
func New(vault string, views ...kit.View) Model {
	return Model{vault: vault, views: views}
}

// WithNewNote returns m with the form that n opens in every tab.
func (m Model) WithNewNote(f Form) Model {
	m.form = f
	return m
}

// Init loads the first tab; the others load when they are opened.
func (m Model) Init() tea.Cmd {
	return m.views[m.active].Init()
}

// Update handles the global keys and passes everything else on.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		for _, v := range m.views {
			v.SetSize(msg.Width, max(msg.Height-chromeHeight, 1))
		}
		if m.form != nil {
			m.form.SetSize(msg.Width, max(msg.Height-chromeHeight, 1))
		}
		return m, nil
	case tea.KeyMsg:
		m.notice = nil
		return m.key(msg)
	case kit.EditedMsg:
		m.notice = msg.Err
	}
	cmds := make([]tea.Cmd, 0, len(m.views)+1)
	for _, v := range m.views {
		cmds = append(cmds, v.Update(msg))
	}
	if m.form != nil {
		cmds = append(cmds, m.form.Update(msg))
	}
	return m, tea.Batch(cmds...)
}

// key handles the root's keys. While the view captures the keyboard, every
// key is the view's, ctrl+c included: superfile's typing keys win over all.
func (m Model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	v := m.views[m.active]
	switch {
	case m.help:
		m.help = false
		return m, nil
	case m.formOpen():
		return m, m.form.Update(msg)
	case v.Capturing():
		return m, v.Update(msg)
	case key.Matches(msg, kit.Keys.Quit), msg.String() == "ctrl+c":
		return m, tea.Quit
	case key.Matches(msg, kit.Keys.Help):
		m.help = true
		return m, nil
	case m.form != nil && key.Matches(msg, kit.Keys.NewNote):
		m.form.Open()
		return m, nil
	case key.Matches(msg, kit.Keys.Tabs):
		if i := int(msg.String()[0] - '1'); i < len(m.views) {
			return m.open(i)
		}
		return m, nil
	}
	return m, v.Update(msg)
}

// globalKeys are the root's keys, for the help line and the overlay.
func (m Model) globalKeys() []key.Binding {
	keys := []key.Binding{kit.Keys.Help, kit.Keys.Tabs}
	if m.form != nil {
		keys = append(keys, kit.Keys.NewNote)
	}
	return append(keys, kit.Keys.Quit)
}

func (m Model) formOpen() bool { return m.form != nil && m.form.Capturing() }

// current is what fills the body: the open form, or else the active view.
func (m Model) current() kit.View {
	if m.formOpen() {
		return m.form
	}
	return m.views[m.active]
}

// open makes view i the active tab and reloads it.
func (m Model) open(i int) (tea.Model, tea.Cmd) {
	m.active = i
	return m, m.views[i].Init()
}

// View draws the tab bar, the active view and the help line.
func (m Model) View() string {
	tabs := []string{kit.Brand.Render("noot")}
	if m.vault != "" {
		tabs[0] += kit.Muted.Render(" · " + m.vault)
	}
	tabs[0] += "  "
	for i, v := range m.views {
		label := fmt.Sprintf("%d %s", i+1, v.Title())
		if i == m.active {
			tabs = append(tabs, kit.ActiveTab.Render(label))
		} else {
			tabs = append(tabs, kit.Tab.Render(label))
		}
	}
	bar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	divider := kit.Divider.Render(strings.Repeat("─", max(m.width, 1)))
	height := max(m.height-chromeHeight, 1)
	content := m.current().View()
	if m.help {
		content = m.helpOverlay()
	}
	body := lipgloss.NewStyle().Height(height).MaxHeight(height).Render(content)
	// The root's keys come first, so ? stays in sight on a narrow terminal.
	keys := append(m.globalKeys(), m.views[m.active].Help()...)
	if m.current().Capturing() {
		keys = m.current().Help()
	}
	help := kit.Help.Render(kit.Short(keys...))
	if m.notice != nil {
		help = kit.Error.Render("editor: " + m.notice.Error())
	}
	return lipgloss.JoinVertical(lipgloss.Left, bar, divider, body, kit.Truncate(help, max(m.width, 1)))
}

// helpOverlay lists every key of the active view and of the root.
func (m Model) helpOverlay() string {
	var b strings.Builder
	b.WriteString(kit.Heading.Render("Toetsen · "+m.views[m.active].Title()) + "\n\n")
	for _, k := range append(m.views[m.active].Help(), m.globalKeys()...) {
		h := k.Help()
		fmt.Fprintf(&b, "  %s  %s\n", kit.Selected.Render(fmt.Sprintf("%-12s", h.Key)), h.Desc)
	}
	b.WriteString("\n" + kit.Muted.Render("Toetsen volgen superfile. Een willekeurige toets sluit dit."))
	return b.String()
}
