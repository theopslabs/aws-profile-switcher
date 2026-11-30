package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel(items []Item) model {
	li := make([]list.Item, len(items))
	for i, it := range items {
		li[i] = it
	}
	l := list.New(li, list.NewDefaultDelegate(), 80, 20)
	l.SetFilteringEnabled(true)
	return model{list: l}
}

// drain runs commands returned by Update (e.g. async filtering) back through the model.
func drain(t *testing.T, m tea.Model, cmd tea.Cmd) tea.Model {
	t.Helper()
	for i := 0; cmd != nil && i < 10; i++ {
		msg := runCmd(cmd)
		switch msg := msg.(type) {
		case tea.BatchMsg:
			for _, c := range msg {
				m = drain(t, m, c)
			}
			return m
		case tea.QuitMsg, nil:
			return m
		default:
			m, cmd = m.Update(msg)
		}
	}
	return m
}

// runCmd executes cmd but gives up after a short time, so timer-based
// commands (cursor blink) don't slow the tests down.
func runCmd(cmd tea.Cmd) tea.Msg {
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		return msg
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}

func typeText(t *testing.T, m tea.Model, s string) tea.Model {
	t.Helper()
	for _, r := range s {
		var cmd tea.Cmd
		m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = drain(t, m, cmd)
	}
	return m
}

func keyMsg(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestEnterSelects(t *testing.T) {
	m := newTestModel([]Item{{Value: "a"}, {Value: "b"}})
	next, _ := m.Update(keyMsg("down"))
	next, cmd := next.Update(keyMsg("enter"))
	got := next.(model)
	if got.choice != "b" || got.quit {
		t.Errorf("choice=%q quit=%v, want b,false", got.choice, got.quit)
	}
	if cmd == nil {
		t.Error("expected tea.Quit command")
	}
}

func TestEscCancels(t *testing.T) {
	m := newTestModel([]Item{{Value: "a"}})
	next, _ := m.Update(keyMsg("esc"))
	if got := next.(model); !got.quit || got.choice != "" {
		t.Errorf("quit=%v choice=%q, want true,\"\"", got.quit, got.choice)
	}
}

func TestTypingFiltersAndEnterSelects(t *testing.T) {
	m := tea.Model(newTestModel([]Item{{Value: "dev"}, {Value: "prod-admin"}, {Value: "prod-readonly"}}))
	m = typeText(t, m, "rdo") // fuzzy: matches prod-readonly only
	if got := m.(model).list.FilterState(); got != list.Filtering {
		t.Fatalf("typing should start filtering, state = %v", got)
	}
	m, _ = m.Update(keyMsg("enter"))
	if got := m.(model); got.choice != "prod-readonly" {
		t.Errorf("choice = %q, want prod-readonly", got.choice)
	}
}

func TestEscClearsFilterThenQuits(t *testing.T) {
	m := tea.Model(newTestModel([]Item{{Value: "dev"}, {Value: "prod"}}))
	m = typeText(t, m, "p")
	m, _ = m.Update(keyMsg("esc"))
	if got := m.(model); got.quit {
		t.Fatal("first esc should clear the filter, not quit")
	}
	m, _ = m.Update(keyMsg("esc"))
	if got := m.(model); !got.quit {
		t.Error("second esc should quit")
	}
}

func TestActiveItemSelectedAfterResize(t *testing.T) {
	items := make([]Item, 30)
	for i := range items {
		items[i] = Item{Value: string(rune('a'+i%26)) + string(rune('0'+i/26)), Active: i == 25}
	}
	m := newTestModel(items)
	m.start = 25
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	if got := next.(model).list.SelectedItem().(Item); !got.Active {
		t.Errorf("selected %q, want the active item", got.Value)
	}
}

func TestFilterMatchesKeywords(t *testing.T) {
	m := tea.Model(newTestModel([]Item{
		{Value: "us-east-1", Keywords: "US East (N. Virginia)"},
		{Value: "ap-southeast-1", Keywords: "Asia Pacific (Singapore)"},
	}))
	m = typeText(t, m, "singa")
	m, _ = m.Update(keyMsg("enter"))
	if got := m.(model).choice; got != "ap-southeast-1" {
		t.Errorf("choice = %q, want ap-southeast-1 (matched by keywords)", got)
	}
}

func TestActiveTitle(t *testing.T) {
	if got := (Item{Value: "x", Active: true}).Title(); got != "x ●" {
		t.Errorf("Title = %q", got)
	}
	if got := (Item{Value: "x"}).FilterValue(); got != "x" {
		t.Errorf("FilterValue = %q", got)
	}
}

func TestPickEmpty(t *testing.T) {
	if _, err := Pick("t", nil); err == nil {
		t.Error("expected error for empty list")
	}
}
