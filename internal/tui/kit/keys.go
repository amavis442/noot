package kit

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// KeyMap is every key of the terminal UI.
type KeyMap struct {
	// Normal mode, as in nvim.
	Confirm       key.Binding
	Quit          key.Binding
	ListUp        key.Binding
	ListDown      key.Binding
	PageUp        key.Binding
	PageDown      key.Binding
	HalfPageUp    key.Binding
	HalfPageDown  key.Binding
	Top           key.Binding
	Bottom        key.Binding
	NextMatch     key.Binding
	PrevMatch     key.Binding
	NextPanel     key.Binding
	PreviousPanel key.Binding
	TogglePreview key.Binding
	Edit          key.Binding
	EditAll       key.Binding
	Help          key.Binding
	ToggleDone    key.Binding
	Create        key.Binding
	Command       key.Binding

	// Typing: these win over every other key while a text field is open.
	ConfirmTyping key.Binding
	CancelTyping  key.Binding

	Parent    key.Binding
	SearchBar key.Binding

	// noot's own, for which nvim has no counterpart.
	Tabs     key.Binding
	Previous key.Binding
	Next     key.Binding
	Today    key.Binding
	Done     key.Binding
	Plan     key.Binding
	NewNote  key.Binding
	// The preview never takes the keyboard, so the list keeps the arrows.
	PreviewDown key.Binding
	PreviewUp   key.Binding
}

// Keys follow nvim's normal mode. Sequences such as gg, gt and ctrl+w w are
// read by the root model, which hands the views home, tab and shift+tab.
var Keys = KeyMap{
	Confirm:       key.NewBinding(key.WithKeys("enter", "right", "l"), key.WithHelp("enter/l", "open in editor")),
	Quit:          key.NewBinding(key.WithKeys("q"), key.WithHelp("q/:q", "stop")),
	ListUp:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "omhoog")),
	ListDown:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "omlaag")),
	PageUp:        key.NewBinding(key.WithKeys("ctrl+b", "pgup"), key.WithHelp("ctrl+b", "pagina omhoog")),
	PageDown:      key.NewBinding(key.WithKeys("ctrl+f", "pgdown"), key.WithHelp("ctrl+f", "pagina omlaag")),
	HalfPageUp:    key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "halve pagina omhoog")),
	HalfPageDown:  key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "halve pagina omlaag")),
	Top:           key.NewBinding(key.WithKeys("home"), key.WithHelp("gg", "begin")),
	Bottom:        key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "eind")),
	NextMatch:     key.NewBinding(key.WithKeys("n"), key.WithHelp("n/N", "volgend/vorig resultaat")),
	PrevMatch:     key.NewBinding(key.WithKeys("N"), key.WithHelp("N", "vorig resultaat")),
	NextPanel:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("ctrl+w w", "volgend paneel")),
	PreviousPanel: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("ctrl+w h", "vorig paneel")),
	TogglePreview: key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "preview aan/uit")),
	Edit:          key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "bewerk")),
	EditAll:       key.NewBinding(key.WithKeys("E"), key.WithHelp("E", "bewerk alles")),
	Help:          key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "alle toetsen")),
	ToggleDone:    key.NewBinding(key.WithKeys("."), key.WithHelp(".", "afgeronde aan/uit")),
	Create:        key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "nieuw")),
	Command:       key.NewBinding(key.WithKeys(":"), key.WithHelp(":", "commando")),

	ConfirmTyping: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "bevestig")),
	CancelTyping:  key.NewBinding(key.WithKeys("ctrl+c", "esc"), key.WithHelp("esc", "annuleer")),

	Parent:    key.NewBinding(key.WithKeys("h", "left", "backspace"), key.WithHelp("h", "terug")),
	SearchBar: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "zoek")),

	Tabs:     key.NewBinding(key.WithKeys("1", "2", "3", "4", "5"), key.WithHelp("1-5/gt", "tab")),
	Previous: key.NewBinding(key.WithKeys("["), key.WithHelp("[", "vorige")),
	Next:     key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "volgende")),
	Today:    key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "vandaag")),
	Done:     key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "klaar")),
	Plan:     key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "plan")),
	NewNote:  key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "nieuwe note")),

	PreviewDown: key.NewBinding(key.WithKeys("ctrl+e", "shift+down"), key.WithHelp("ctrl+e/y", "preview scrollen")),
	PreviewUp:   key.NewBinding(key.WithKeys("ctrl+y", "shift+up"), key.WithHelp("ctrl+y", "preview omhoog")),
}

// KeyOwner is a view that claims a key the root would otherwise handle, as
// the reminders tab claims o for a new reminder.
type KeyOwner interface {
	OwnsKey(msg tea.KeyMsg) bool
}

// Short renders bindings for the help line: "e bewerk · / zoek".
func Short(bindings ...key.Binding) string {
	parts := make([]string, 0, len(bindings))
	for _, b := range bindings {
		h := b.Help()
		parts = append(parts, h.Key+" "+h.Desc)
	}
	return strings.Join(parts, " · ")
}

// WithDesc returns b with another description, for a view that gives the key
// its own meaning ("[" is the previous day in one tab, the previous week in
// another).
func WithDesc(b key.Binding, desc string) key.Binding {
	b.SetHelp(b.Help().Key, desc)
	return b
}
