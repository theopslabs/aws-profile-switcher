// Package tui implements the interactive fuzzy-search picker. It renders to
// stderr so stdout stays free for eval output.
package tui

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ErrCancelled is returned when the user quits without choosing.
var ErrCancelled = errors.New("cancelled")

// Item is one selectable row.
type Item struct {
	Value  string // returned on selection and used for filtering
	Detail string // secondary line, e.g. "sso · ap-southeast-1"
	Active bool   // currently selected in the environment
	// Keywords are extra searchable text, e.g. "Asia Pacific (Singapore)" for a region.
	Keywords string
}

func (i Item) Title() string {
	if i.Active {
		return i.Value + " ●"
	}
	return i.Value
}
func (i Item) Description() string { return i.Detail }
func (i Item) FilterValue() string {
	if i.Keywords == "" {
		return i.Value
	}
	return i.Value + " " + i.Keywords
}

type model struct {
	list   list.Model
	start  int  // index of the active item, applied once the size is known
	sized  bool // received the first WindowSizeMsg
	choice string
	quit   bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height-1)
		if !m.sized {
			// Pagination depends on the height, so select only after sizing.
			m.list.Select(m.start)
			m.sized = true
		}
		return m, nil

	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			switch msg.String() {
			case "ctrl+c":
				return m.cancel()
			case "esc":
				if m.list.FilterValue() == "" {
					return m.cancel()
				}
				// otherwise let the list clear the filter
			case "enter":
				return m.selectCurrent()
			case "up", "ctrl+p", "ctrl+k":
				m.list.CursorUp()
				return m, nil
			case "down", "ctrl+n", "ctrl+j":
				m.list.CursorDown()
				return m, nil
			}
			break
		}

		switch msg.String() {
		case "ctrl+c", "esc":
			return m.cancel()
		case "enter":
			return m.selectCurrent()
		}
		// fzf-style: typing any printable character starts filtering with it.
		if msg.Type == tea.KeyRunes && !msg.Alt {
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
			var cmd2 tea.Cmd
			m.list, cmd2 = m.list.Update(msg)
			return m, tea.Batch(cmd, cmd2)
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) cancel() (tea.Model, tea.Cmd) {
	m.quit = true
	return m, tea.Quit
}

func (m model) selectCurrent() (tea.Model, tea.Cmd) {
	it, ok := m.list.SelectedItem().(Item)
	if !ok {
		return m, nil // filtered down to nothing; keep the picker open
	}
	m.choice = it.Value
	return m, tea.Quit
}

func (m model) View() string { return m.list.View() }

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF9900")).Padding(0, 1)
	selectedTitle = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#FF9900")).Foreground(lipgloss.Color("#FF9900")).Padding(0, 0, 0, 1)
)

// Pick shows items under title and returns the chosen Value.
// The cursor starts on the active item; typing filters. Returns ErrCancelled on esc/ctrl+c.
func Pick(title string, items []Item) (string, error) {
	return pick(title, items, os.Stderr)
}

func pick(title string, items []Item, out io.Writer) (string, error) {
	if len(items) == 0 {
		return "", errors.New("nothing to choose from")
	}
	listItems := make([]list.Item, len(items))
	start := 0
	for i, it := range items {
		listItems[i] = it
		if it.Active {
			start = i
		}
	}

	d := list.NewDefaultDelegate()
	d.Styles.SelectedTitle = selectedTitle
	d.Styles.SelectedDesc = selectedTitle.Foreground(lipgloss.Color("#C77700"))

	l := list.New(listItems, d, 0, 0)
	l.Title = title
	l.Styles.Title = titleStyle
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	// Letters start a search, so don't advertise j/k/q as shortcuts.
	l.KeyMap.CursorUp.SetKeys("up", "ctrl+p")
	l.KeyMap.CursorUp.SetHelp("↑", "up")
	l.KeyMap.CursorDown.SetKeys("down", "ctrl+n")
	l.KeyMap.CursorDown.SetHelp("↓", "down")
	l.KeyMap.Quit.SetKeys("esc")
	l.KeyMap.Quit.SetHelp("esc", "quit")
	l.KeyMap.NextPage.SetKeys("right", "pgdown")
	l.KeyMap.NextPage.SetHelp("→/pgdn", "next page")
	l.KeyMap.PrevPage.SetKeys("left", "pgup")
	l.KeyMap.PrevPage.SetHelp("←/pgup", "prev page")
	l.KeyMap.GoToStart.SetKeys("home")
	l.KeyMap.GoToStart.SetHelp("home", "go to start")
	l.KeyMap.GoToEnd.SetKeys("end")
	l.KeyMap.GoToEnd.SetHelp("end", "go to end")
	l.KeyMap.Filter.SetHelp("type", "search")
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select"))}
	}

	opts := []tea.ProgramOption{tea.WithOutput(out), tea.WithAltScreen()}
	// Read keys from the terminal even if stdin is redirected.
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		opts = append(opts, tea.WithInputTTY())
	}
	final, err := tea.NewProgram(model{list: l, start: start}, opts...).Run()
	if err != nil {
		return "", fmt.Errorf("run picker: %w", err)
	}
	m := final.(model)
	if m.quit || m.choice == "" {
		return "", ErrCancelled
	}
	return m.choice, nil
}
