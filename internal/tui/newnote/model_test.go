package newnote

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/amavis442/noot/internal/app"
	"github.com/amavis442/noot/internal/domain"
	"github.com/amavis442/noot/internal/tui/kit/kittest"
)

var now = time.Date(2026, 12, 9, 15, 0, 0, 0, time.Local)

// fakeNotes records the drafts it is asked to create.
type fakeNotes struct {
	drafts []app.NoteDraft
	err    error
}

func (f *fakeNotes) CreateNote(_ context.Context, d app.NoteDraft, at time.Time) (*domain.NoteRef, error) {
	if !at.Equal(now) {
		return nil, fmt.Errorf("created at %v", at)
	}
	f.drafts = append(f.drafts, d)
	if f.err != nil {
		return nil, f.err
	}
	return &domain.NoteRef{Path: "zettels/" + strings.ToLower(d.Title) + ".md", Title: d.Title}, nil
}

func newModel() (*Model, *fakeNotes, *kittest.Editor) {
	notes, ed := &fakeNotes{}, &kittest.Editor{}
	m := New(context.Background(), notes, ed, func() time.Time { return now })
	m.SetSize(80, 20)
	return m, notes, ed
}

func TestClosedUntilOpened(t *testing.T) {
	m, _, _ := newModel()
	if m.Capturing() {
		t.Fatal("the form starts closed")
	}
	m.Open()
	if !m.Capturing() || !strings.Contains(m.View(), "Titel") {
		t.Fatalf("open form asks for a title:\n%s", m.View())
	}
}

func TestTitleAndTagsCreateTheNoteAndOpenIt(t *testing.T) {
	m, notes, ed := newModel()
	m.Open()
	kittest.Type(t, m, "Defer", "enter")
	if !strings.Contains(m.View(), "Tags") {
		t.Fatalf("after the title it asks for tags:\n%s", m.View())
	}
	kittest.Type(t, m, "#til go, cli", "enter")

	want := []app.NoteDraft{{Title: "Defer", Tags: []string{"til", "go", "cli"}}}
	if !reflect.DeepEqual(notes.drafts, want) {
		t.Fatalf("drafts = %+v", notes.drafts)
	}
	if !reflect.DeepEqual(ed.Opened, []string{"zettels/defer.md"}) {
		t.Fatalf("opened = %v", ed.Opened)
	}
	if m.Capturing() {
		t.Fatal("the form closes once the note is made")
	}
}

func TestNoTagsIsFine(t *testing.T) {
	m, notes, _ := newModel()
	m.Open()
	kittest.Type(t, m, "Kort", "enter", "enter")
	if len(notes.drafts) != 1 || notes.drafts[0].Tags != nil {
		t.Fatalf("drafts = %+v", notes.drafts)
	}
}

func TestEmptyTitleOrEscCancels(t *testing.T) {
	for _, keys := range [][]string{{"enter"}, {"Iets", "esc"}, {"Iets", "enter", "esc"}, {"ctrl+c"}} {
		m, notes, ed := newModel()
		m.Open()
		kittest.Type(t, m, keys...)
		if m.Capturing() || len(notes.drafts) != 0 || len(ed.Opened) != 0 {
			t.Fatalf("%v: capturing %v, drafts %v, opened %v", keys, m.Capturing(), notes.drafts, ed.Opened)
		}
	}
}

func TestAnErrorKeepsTheFormOpen(t *testing.T) {
	m, notes, ed := newModel()
	notes.err = fmt.Errorf("%w: tag %q may only contain letters", app.ErrInvalidNote, "a!")
	m.Open()
	kittest.Type(t, m, "Iets", "enter", "a!", "enter")
	if !m.Capturing() || len(ed.Opened) != 0 || !strings.Contains(m.View(), "may only contain letters") {
		t.Fatalf("error should show in the open form:\n%s", m.View())
	}
	notes.err = nil
	kittest.Type(t, m, "backspace", "enter")
	if m.Capturing() || len(ed.Opened) != 1 {
		t.Fatalf("fixing the tags makes the note: opened %v", ed.Opened)
	}
}

func TestReopeningStartsClean(t *testing.T) {
	m, notes, _ := newModel()
	notes.err = errors.New("disk full")
	m.Open()
	kittest.Type(t, m, "Iets", "enter", "enter", "esc")
	m.Open()
	if out := m.View(); strings.Contains(out, "disk full") || strings.Contains(out, "Iets") || !strings.Contains(out, "Titel") {
		t.Fatalf("reopened form:\n%s", out)
	}
}

func TestParseTags(t *testing.T) {
	cases := map[string][]string{
		"":              nil,
		"   ":           nil,
		"til":           {"til"},
		"#til #go":      {"til", "go"},
		"til, go,,cli ": {"til", "go", "cli"},
		"til til":       {"til"},
	}
	for in, want := range cases {
		if got := parseTags(in); !reflect.DeepEqual(got, want) {
			t.Errorf("parseTags(%q) = %#v, want %#v", in, got, want)
		}
	}
}
