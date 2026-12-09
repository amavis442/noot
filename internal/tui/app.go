// Package tui is the terminal UI behind `noot tui`: a Bubble Tea program with
// one tab per view (search, journal, agenda, reminders) over the app use cases.
package tui

import (
	"fmt"
	"strings"

	"github.com/amavis442/noot/internal/tui/kit"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// chromeHeight is the number of lines around the active view: the tab bar,
// the divider under it and the help line.
const chromeHeight = 3

// Model is the root model: a tab bar over the active view.
type Model struct {
	vault   string // registered vault name, "" when unregistered
	views   []kit.View
	active  int
	width   int
	height  int
	notice  string          // an error shown on the help line until the next key
	help    bool            // the ? overlay with every key is open
	form    Form            // the new-note form; nil when there is none
	pending string          // the first key of a sequence: "g" or "ctrl+w"
	cmdline bool            // the : command line has the keyboard
	cmd     textinput.Model // the : command line
}

// Form is a form the root opens over the active view, such as the new-note
// form. While it is open it has the keyboard and replaces the view.
type Form interface {
	kit.View
	Open()
}

// New returns the root model showing views as tabs, the first one active.
func New(vault string, views ...kit.View) Model {
	in := textinput.New()
	in.Prompt = ":"
	in.Cursor.SetMode(cursor.CursorStatic)
	return Model{vault: vault, views: views, cmd: in}
}

// WithNewNote returns m with the form that o opens in every tab.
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
		m.notice = ""
		return m.key(msg)
	case kit.EditedMsg:
		if msg.Err != nil {
			m.notice = "editor: " + msg.Err.Error()
		}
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
// key is the view's, ctrl+c included: the typing keys win over all.
func (m Model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && !msg.Paste && !m.typing() {
		return m.keys(msg)
	}
	v := m.views[m.active]
	switch {
	case m.help:
		m.help = false
		return m, nil
	case m.cmdline:
		return m.commandKey(msg)
	case m.formOpen():
		return m, m.form.Update(msg)
	case v.Capturing():
		return m, v.Update(msg)
	case m.pending != "":
		return m.sequence(msg)
	case owns(v, msg):
		return m, v.Update(msg)
	case key.Matches(msg, kit.Keys.Quit), msg.String() == "ctrl+c":
		return m, tea.Quit
	case key.Matches(msg, kit.Keys.Command):
		m.cmdline = true
		m.cmd.SetValue("")
		m.cmd.Focus()
		return m, nil
	case msg.String() == "g", msg.String() == "ctrl+w":
		m.pending = msg.String()
		return m, nil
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

// keys handles runes that arrived in one message, as a terminal delivers
// keys that come in faster than they are read: one by one, until one of them
// opens a text field, which then gets the rest as it came.
func (m Model) keys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	for i, r := range msg.Runes {
		if m.typing() {
			rest := msg
			rest.Runes = msg.Runes[i:]
			next, cmd := m.key(rest)
			return next, tea.Batch(append(cmds, cmd)...)
		}
		one := msg
		one.Runes = []rune{r}
		next, cmd := m.key(one)
		m = next.(Model)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

// typing is true while a text field has the keyboard.
func (m Model) typing() bool {
	return m.cmdline || m.formOpen() || m.views[m.active].Capturing()
}

func owns(v kit.View, msg tea.KeyMsg) bool {
	o, ok := v.(kit.KeyOwner)
	return ok && o.OwnsKey(msg)
}

// sequence finishes a key sequence of nvim's normal mode. The views see gg as
// home and ctrl+w w/l/h as tab and shift+tab; a key that ends no sequence
// drops the pending one and is handled on its own, as nvim does.
func (m Model) sequence(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	first := m.pending
	m.pending = ""
	v, n := m.views[m.active], len(m.views)
	switch first + " " + msg.String() {
	case "g g":
		return m, v.Update(tea.KeyMsg{Type: tea.KeyHome})
	case "g t":
		return m.open((m.active + 1) % n)
	case "g T":
		return m.open((m.active + n - 1) % n)
	case "ctrl+w w", "ctrl+w l", "ctrl+w ctrl+w":
		return m, v.Update(tea.KeyMsg{Type: tea.KeyTab})
	case "ctrl+w h":
		return m, v.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	}
	return m.key(msg)
}

// commandKey handles typing on the : command line.
func (m Model) commandKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, kit.Keys.CancelTyping):
		m.closeCommand()
		return m, nil
	case key.Matches(msg, kit.Keys.ConfirmTyping):
		c := strings.TrimSpace(m.cmd.Value())
		m.closeCommand()
		switch c {
		case "":
			return m, nil
		case "q", "q!", "qa", "qa!", "qall", "quit", "quit!", "wq", "x":
			return m, tea.Quit
		}
		m.notice = "Onbekend commando: " + c
		return m, nil
	}
	var cmd tea.Cmd
	m.cmd, cmd = m.cmd.Update(msg)
	return m, cmd
}

func (m *Model) closeCommand() {
	m.cmdline = false
	m.cmd.Blur()
}

// globalKeys are the root's keys, for the help line and the overlay.
func (m Model) globalKeys() []key.Binding {
	keys := []key.Binding{kit.Keys.Help, kit.Keys.Tabs}
	if m.form != nil && !owns(m.views[m.active], tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(kit.Keys.NewNote.Keys()[0])}) {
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
	switch {
	case m.cmdline:
		help = m.cmd.View()
	case m.notice != "":
		help = kit.Error.Render(m.notice)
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
	b.WriteString("\n" + kit.Muted.Render("Toetsen volgen nvim. Een willekeurige toets sluit dit."))
	return b.String()
}
