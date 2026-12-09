package tui_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amavis442/noot/internal/app"
	"github.com/amavis442/noot/internal/config"
	"github.com/amavis442/noot/internal/domain"
	"github.com/amavis442/noot/internal/storage/sqlite"
	"github.com/amavis442/noot/internal/tui"
	"github.com/amavis442/noot/internal/tui/kit"
	"github.com/amavis442/noot/internal/tui/kit/kittest"
	"github.com/amavis442/noot/internal/vault"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
)

var now = time.Date(2026, 10, 31, 14, 0, 0, 0, time.Local)

// newVault returns a service over a fresh vault and index with one note.
func newVault(t *testing.T) *app.Service {
	t.Helper()
	v := &vault.Vault{Root: t.TempDir()}
	if err := v.Init(config.KindPersonal); err != nil {
		t.Fatal(err)
	}
	note := "---\ntitle: Zuurdesem\ntags: [bakken]\n---\n# Zuurdesem\n\nVoeden met rogge.\n"
	if err := os.WriteFile(filepath.Join(v.Root, "zuurdesem.md"), []byte(note), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := sqlite.Open(v.IndexFile())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	svc := &app.Service{Vault: v, Store: st}
	if _, err := svc.Sync(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	return svc
}

func start(t *testing.T, svc *app.Service, ed kit.Editing) *teatest.TestModel {
	t.Helper()
	ports := tui.Ports{Notes: svc, Journal: svc, Agenda: svc, Reminders: svc, Todo: svc, NewNote: svc}
	opts := tui.Options{Editor: ed, Markdown: kit.NewGlamour("notty"), Now: func() time.Time { return now }}
	m := tui.New("test", tui.Views(context.Background(), ports, opts)...).WithNewNote(tui.NewNote(context.Background(), ports, opts))
	return teatest.NewTestModel(t, m, teatest.WithInitialTermSize(110, 30))
}

func waitFor(t *testing.T, tm *teatest.TestModel, text string) {
	t.Helper()
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool { return bytes.Contains(b, []byte(text)) },
		teatest.WithDuration(10*time.Second), teatest.WithCheckInterval(20*time.Millisecond))
}

func finalView(t *testing.T, tm *teatest.TestModel) string {
	t.Helper()
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	return tm.FinalModel(t, teatest.WithFinalTimeout(10*time.Second)).View()
}

func TestSearchShowsTheNoteFromTheIndex(t *testing.T) {
	tm := start(t, newVault(t), &kittest.Editor{})
	tm.Type("/rogge")
	waitFor(t, tm, "Voeden met rogge")
	out := finalView(t, tm)
	if !strings.Contains(out, "zuurdesem.md") || strings.Contains(out, "title: Zuurdesem") {
		t.Fatalf("view:\n%s", out)
	}
}

func TestTabPicksASearchResult(t *testing.T) {
	svc := newVault(t)
	if err := os.WriteFile(svc.Vault.Abs("brood.md"), []byte("# Brood\n\nOok met rogge, 24 uur rijzen.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Sync(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	hits, err := svc.Search(context.Background(), domain.SearchQuery{Text: "rogge", Limit: 50})
	if err != nil || len(hits) != 2 {
		t.Fatalf("hits = %+v, %v", hits, err)
	}
	ed := &kittest.Editor{}
	tm := start(t, svc, ed)
	// The query goes in as one message, as when pasted: typed key by key,
	// each prefix is a search of its own, and "r" ranks the two notes the
	// other way round. If that list shows before tab and j, j picks from it
	// and the selection stays on that note once "rogge" answers (#35).
	tm.Type("/")
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("rogge")})
	waitFor(t, tm, "brood.md")
	tm.Send(tea.KeyMsg{Type: tea.KeyTab})
	tm.Type("je")
	waitFor(t, tm, "▸ "+hits[1].Title)
	finalView(t, tm)
	if len(ed.Opened) != 1 || ed.Opened[0] != hits[1].Path {
		t.Fatalf("tab, j, e should open the second result %s, opened %v", hits[1].Path, ed.Opened)
	}
}
func TestJournalAndAgendaAreCreatedOnOpening(t *testing.T) {
	svc := newVault(t)
	tm := start(t, svc, &kittest.Editor{})
	tm.Type("2")
	waitFor(t, tm, "zaterdag 31 oktober 2026")
	tm.Type("3")
	waitFor(t, tm, "Week 44")
	finalView(t, tm)
	for _, rel := range []string{"journal/2026-10-31.md", vault.AgendaPath(now)} {
		if _, err := os.Stat(svc.Vault.Abs(rel)); err != nil {
			t.Errorf("%s was not created: %v", rel, err)
		}
	}
}

func TestRemindersAreAddedAndPlannedInTheVault(t *testing.T) {
	svc := newVault(t)
	tm := start(t, svc, &kittest.Editor{})
	tm.Type("4")
	waitFor(t, tm, "Geen open herinneringen")
	tm.Type("o")
	tm.Type("Kaas kopen")
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	tm.Type("monday")
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	waitFor(t, tm, "Toegevoegd")
	tm.Type("p")
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	waitFor(t, tm, "Gepland op")
	finalView(t, tm)

	rs, err := svc.Reminders(false)
	if err != nil || len(rs) != 1 || rs[0].Text != "Kaas kopen" || rs[0].Due != "2026-11-02" || rs[0].Planned != "2026-10-31" {
		t.Fatalf("reminders = %+v, %v", rs, err)
	}
	agenda, err := os.ReadFile(svc.Vault.Abs(vault.AgendaPath(now)))
	if err != nil || !strings.Contains(string(agenda), "Kaas kopen") {
		t.Fatalf("agenda:\n%s\n%v", agenda, err)
	}
}

func TestAgendaSavesOneDayInTheWeekFile(t *testing.T) {
	svc := newVault(t)
	ed := &kittest.Editor{Change: func(_, content string) string { return content + "\n- [ ] Kaas kopen" }}
	tm := start(t, svc, ed)
	tm.Type("3")
	waitFor(t, tm, "Saturday 31 October")
	tm.Type("je")
	waitFor(t, tm, "Opgeslagen: zondag 1 november")
	finalView(t, tm)

	week, err := svc.Agenda(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range week.Days {
		if has := strings.Contains(d.Content, "Kaas kopen"); has != (d.Date == "2026-11-01") {
			t.Errorf("%s: Kaas kopen = %v, want it on Sunday only", d.Date, has)
		}
	}
}

func TestTodoTabTicksTasksInTheirFiles(t *testing.T) {
	svc := newVault(t)
	if err := os.MkdirAll(svc.Vault.Abs("agenda"), 0o755); err != nil {
		t.Fatal(err)
	}
	backlog := "# Agenda\n\n## Planned\n\n- [ ] **Rust leren** (ooit)\n\n## Done\n\n"
	if err := os.WriteFile(svc.Vault.Abs("agenda/agenda.md"), []byte(backlog), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		text string
		due  time.Time
	}{{"Tandarts bellen", time.Date(2026, 10, 29, 0, 0, 0, 0, time.Local)}, {"Brood bakken", time.Date(2026, 10, 31, 0, 0, 0, 0, time.Local)}} {
		if _, err := svc.AddReminder(r.text, r.due, now); err != nil {
			t.Fatal(err)
		}
	}

	tm := start(t, svc, &kittest.Editor{})
	tm.Type("5")
	waitFor(t, tm, "Rust leren") // the last task of the list
	// Each tick takes the task off the list, so the cursor is on the next one:
	// the overdue reminder, the one for today, then the backlog item.
	tm.Type(" ")
	waitFor(t, tm, "Afgevinkt: Tandarts bellen")
	tm.Type("x")
	waitFor(t, tm, "Afgevinkt: Brood bakken")
	tm.Type("x")
	waitFor(t, tm, "Afgevinkt: **Rust leren** (ooit)")
	finalView(t, tm)

	rs, err := svc.Reminders(false)
	if err != nil || len(rs) != 0 {
		t.Fatalf("open reminders = %+v, %v", rs, err)
	}
	b, err := os.ReadFile(svc.Vault.Abs("agenda/agenda.md"))
	if err != nil || !strings.Contains(string(b), "## Done\n\n- [x] **Rust leren** (ooit) · done 2026-10-31\n") {
		t.Fatalf("agenda.md:\n%s\n%v", b, err)
	}
}

func TestNewNoteIsWrittenIndexedAndOpened(t *testing.T) {
	svc := newVault(t)
	ed := &kittest.Editor{}
	tm := start(t, svc, ed)
	tm.Type("2")
	waitFor(t, tm, "zaterdag 31 oktober 2026")
	tm.Type("o")
	waitFor(t, tm, "Titel")
	tm.Type("Defer runs LIFO")
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	waitFor(t, tm, "Tags")
	tm.Type("til go")
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	waitFor(t, tm, "zaterdag 31 oktober 2026") // the form closed: the note is made
	tm.Type("1/LIFO")
	waitFor(t, tm, "Defer runs LIFO")
	finalView(t, tm)

	if len(ed.Opened) != 1 || !strings.HasPrefix(ed.Opened[0], "zettels/") {
		t.Fatalf("opened %v", ed.Opened)
	}
	body, err := os.ReadFile(svc.Vault.Abs(ed.Opened[0]))
	if err != nil || !strings.Contains(string(body), "title: Defer runs LIFO") || !strings.Contains(string(body), "til") {
		t.Fatalf("note:\n%s\n%v", body, err)
	}
	hits, err := svc.Search(context.Background(), domain.SearchQuery{Tags: []string{"til"}, Limit: 5})
	if err != nil || len(hits) != 1 || hits[0].Path != ed.Opened[0] {
		t.Fatalf("tag search = %+v, %v", hits, err)
	}
}
