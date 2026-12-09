package cli

import (
	"errors"
	"os"
	"time"

	"github.com/amavis442/noot/internal/tui"
	"github.com/amavis442/noot/internal/tui/kit"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

func cmdTUI(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Interactive terminal UI: search, journal, agenda, reminders and todo",
		Long: `Opens the selected vault in a full-screen terminal UI with five tabs:

  1 Search      / opens the search bar; results while you type ("#tag" filters),
                the note rendered beside them
  2 Today       the journal note of a day; [ and ] browse days
  3 Agenda      the weekly agenda, day by day, opened at today; [ and ] browse weeks,
                arrows pick a day, e edits that day only, E the whole week
  4 Reminders   add (o), tick off (x), plan into the agenda (p), show done ones (.)
  5 Todo        every task of reminders, backlog and week agendas by when it is due;
                space/x ticks off, enter opens the source file, p plans a reminder,
                a shows done ones

The keys follow nvim's normal mode: j/k or arrows move, gg/G jump to the
first/last line, ctrl+d/ctrl+u move half a page, ctrl+f/ctrl+b a page,
n/N go to the next/previous search result, enter/l/right opens the selected
note in $VISUAL / $EDITOR (e does too, in every tab), ctrl+w w/l/h (or tab)
switch panels, / searches, f toggles the preview, ? lists every key, q or :q
quits. ctrl+e/ctrl+y scroll the preview, which never takes the keyboard.
While typing, enter confirms and esc/ctrl+c cancels. 1-5 and gt/gT switch tabs.

o makes a new note in every tab: it asks for a title and optional tags
(e.g. "til go"), writes the note to zettels/ and opens it in the editor.

Needs an interactive terminal; scripts and agents use the other commands.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return errors.New("noot tui needs an interactive terminal; in scripts use search, today, agenda or reminder")
			}
			return run(cmd, opts, true, func(e *env) error {
				ports := tui.Ports{Notes: e.svc, Journal: e.svc, Agenda: e.svc, Reminders: e.svc, Todo: e.svc, NewNote: e.svc}
				opts := tui.Options{
					Editor:   kit.External{Abs: e.svc.Vault.Abs},
					Markdown: kit.NewGlamour(markdownStyle()),
					Now:      time.Now,
				}
				m := tui.New(e.name, tui.Views(e.ctx, ports, opts)...).WithNewNote(tui.NewNote(e.ctx, ports, opts))
				_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(e.ctx)).Run()
				return err
			})
		},
	}
}

func isTerminal(f *os.File) bool { return isatty.IsTerminal(f.Fd()) }

// markdownStyle picks the glamour style for the terminal: none with NO_COLOR,
// else one for its background.
func markdownStyle() string {
	switch {
	case os.Getenv("NO_COLOR") != "":
		return "notty"
	case lipgloss.HasDarkBackground():
		return "dark"
	}
	return "light"
}
