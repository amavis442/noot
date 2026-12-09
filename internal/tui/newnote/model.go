// Package newnote is the form of the terminal UI that creates a plain note:
// a title, optional tags, and then the note opens in the editor.
package newnote

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/amavis442/noot/internal/app"
	"github.com/amavis442/noot/internal/domain"
	"github.com/amavis442/noot/internal/tui/kit"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Notes is what the form needs from the app layer.
type Notes interface {
	CreateNote(ctx context.Context, d app.NoteDraft, now time.Time) (*domain.NoteRef, error)
}

// step is the field the keyboard is in.
type step int

const (
	closed step = iota
	askTitle
	askTags
)

// createdMsg carries the result of CreateNote.
type createdMsg struct {
	ref *domain.NoteRef
	err error
}

// Model is the new-note form. It implements kit.View, so the root can size,
// draw and feed it like a tab.
type Model struct {
	ctx    context.Context
	notes  Notes
	editor kit.Editor
	now    func() time.Time

	step   step
	input  textinput.Model
	title  string
	err    error
	width  int
	height int
}

// New returns the closed form.
func New(ctx context.Context, n Notes, ed kit.Editor, now func() time.Time) *Model {
	in := textinput.New()
	in.Cursor.SetMode(cursor.CursorStatic)
	return &Model{ctx: ctx, notes: n, editor: ed, now: now, input: in}
}

// Title names the form in the help overlay.
func (m *Model) Title() string { return "Nieuwe note" }

// Init does nothing: the form has nothing to load.
func (m *Model) Init() tea.Cmd { return nil }

// Open starts the form afresh at the title.
func (m *Model) Open() {
	m.title, m.err = "", nil
	m.ask(askTitle, "Titel: ", "bijv. Defer runs LIFO")
}

// Capturing is true while the form is open: it has the keyboard then.
func (m *Model) Capturing() bool { return m.step != closed }

// Help lists the typing keys.
func (m *Model) Help() []key.Binding {
	return []key.Binding{kit.Keys.ConfirmTyping, kit.Keys.CancelTyping}
}

// SetSize sets the room for the form.
func (m *Model) SetSize(width, height int) {
	m.width, m.height = width, height
	m.input.Width = max(width-16, 10)
}

// Update handles typing and the result of creating the note.
func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.step == closed {
			return nil
		}
		return m.key(msg)
	case createdMsg:
		if msg.err != nil {
			m.err = msg.err
			return nil
		}
		m.close()
		return m.editor.Edit(msg.ref.Path)
	}
	return nil
}

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, kit.Keys.CancelTyping):
		m.close()
		return nil
	case key.Matches(msg, kit.Keys.ConfirmTyping):
		return m.confirm()
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

// confirm moves from the title to the tags, and from the tags to the note.
func (m *Model) confirm() tea.Cmd {
	value := strings.TrimSpace(m.input.Value())
	m.err = nil
	if m.step == askTitle {
		if value == "" {
			m.close()
			return nil
		}
		m.title = value
		m.ask(askTags, "Tags: ", "optioneel, bijv. til go")
		return nil
	}
	draft := app.NoteDraft{Title: m.title, Tags: parseTags(value)}
	return func() tea.Msg {
		ref, err := m.notes.CreateNote(m.ctx, draft, m.now())
		return createdMsg{ref: ref, err: err}
	}
}

func (m *Model) ask(s step, prompt, placeholder string) {
	m.step = s
	m.input.Prompt, m.input.Placeholder = prompt, placeholder
	m.input.SetValue("")
	m.input.Focus()
}

func (m *Model) close() {
	m.step = closed
	m.input.Blur()
}

// parseTags splits tags on spaces and commas and drops a leading #, as people
// type them in a note.
func parseTags(s string) []string {
	var tags []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if t := strings.TrimPrefix(f, "#"); t != "" && !slices.Contains(tags, t) {
			tags = append(tags, t)
		}
	}
	return tags
}

// View draws the form: the title once given, the open field and any error.
func (m *Model) View() string {
	lines := []string{kit.Heading.Render("Nieuwe note") + kit.Muted.Render("  in "+app.NewNoteDir+"/"), ""}
	if m.step == askTags {
		lines = append(lines, "Titel: "+m.title)
	}
	lines = append(lines, m.input.View())
	if m.err != nil {
		lines = append(lines, "", kit.Error.Render(m.err.Error()))
	}
	return kit.Box(lipgloss.JoinVertical(lipgloss.Left, lines...), m.width, m.height, true)
}
