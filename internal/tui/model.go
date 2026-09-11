// Package tui is the two-pane viewer: commits on the left, the selected
// commit's entity delta on the right.
package tui

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/MuskanPaliwal/entire-lens/internal/delta"
	"github.com/MuskanPaliwal/entire-lens/internal/gitlog"
	"github.com/MuskanPaliwal/entire-lens/internal/graph"
)

type keyMap struct {
	Up, Down, Top, Bottom, ScrollUp, ScrollDown, Quit key.Binding
}

var keys = keyMap{
	Up:         key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("j/k", "select commit")),
	Down:       key.NewBinding(key.WithKeys("j", "down")),
	Top:        key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g/G", "first/last")),
	Bottom:     key.NewBinding(key.WithKeys("G", "end")),
	ScrollUp:   key.NewBinding(key.WithKeys("pgup", "ctrl+u"), key.WithHelp("pgup/pgdn", "scroll delta")),
	ScrollDown: key.NewBinding(key.WithKeys("pgdown", "ctrl+d")),
	Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c", "esc"), key.WithHelp("q", "quit")),
}

// fetchResult caches one commit's analysis; exactly one of d or err is set.
type fetchResult struct {
	d   *delta.Delta
	err error
}

type deltaMsg struct {
	sha string
	res fetchResult
}

type Model struct {
	repoDir    string
	maxSeconds int

	commits  []gitlog.Commit
	selected int
	offset   int // first visible commit row

	cache    map[string]fetchResult
	inflight string // SHA being analyzed; one subprocess at a time

	spinner spinner.Model
	vp      viewport.Model
	width   int
	height  int
	ready   bool
}

func New(repoDir string, commits []gitlog.Commit, maxSeconds int) Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("246"))
	return Model{
		repoDir:    repoDir,
		maxSeconds: maxSeconds,
		commits:    commits,
		cache:      make(map[string]fetchResult),
		spinner:    sp,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.fetchSelected())
}

// fetchSelected starts analyzing the selected commit unless it is cached or a
// fetch is already running. Fetches are serialized: the completion handler
// re-invokes this, so the pipeline always converges on the current selection.
func (m *Model) fetchSelected() tea.Cmd {
	if len(m.commits) == 0 || m.inflight != "" {
		return nil
	}
	sha := m.commits[m.selected].SHA
	if _, ok := m.cache[sha]; ok {
		return nil
	}
	m.inflight = sha
	repoDir, maxSeconds := m.repoDir, m.maxSeconds
	return func() tea.Msg {
		r, err := graph.Run(context.Background(), repoDir, sha, maxSeconds)
		if err != nil {
			return deltaMsg{sha: sha, res: fetchResult{err: err}}
		}
		return deltaMsg{sha: sha, res: fetchResult{d: delta.Build(r)}}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case deltaMsg:
		m.cache[msg.sha] = msg.res
		m.inflight = ""
		if m.ready {
			m.refreshDelta()
		}
		return m, m.fetchSelected()

	case tea.KeyPressMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		vpW, vpH := m.deltaPaneSize()
		if !m.ready {
			m.vp = viewport.New(viewport.WithWidth(vpW), viewport.WithHeight(vpH))
			m.ready = true
		} else {
			m.vp.SetWidth(vpW)
			m.vp.SetHeight(vpH)
		}
		m.refreshDelta()
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, keys.Down):
		return m.moveSelection(m.selected + 1)
	case key.Matches(msg, keys.Up):
		return m.moveSelection(m.selected - 1)
	case key.Matches(msg, keys.Top):
		return m.moveSelection(0)
	case key.Matches(msg, keys.Bottom):
		return m.moveSelection(len(m.commits) - 1)
	case key.Matches(msg, keys.ScrollUp):
		if m.ready {
			m.vp.HalfPageUp()
		}
		return m, nil
	case key.Matches(msg, keys.ScrollDown):
		if m.ready {
			m.vp.HalfPageDown()
		}
		return m, nil
	}
	return m, nil
}

func (m Model) moveSelection(to int) (tea.Model, tea.Cmd) {
	if len(m.commits) == 0 {
		return m, nil
	}
	if to < 0 {
		to = 0
	}
	if to >= len(m.commits) {
		to = len(m.commits) - 1
	}
	if to == m.selected {
		return m, nil
	}
	m.selected = to
	visible := m.listHeight()
	if m.selected < m.offset {
		m.offset = m.selected
	}
	if m.selected >= m.offset+visible {
		m.offset = m.selected - visible + 1
	}
	if m.ready {
		m.refreshDelta()
		m.vp.GotoTop()
	}
	return m, m.fetchSelected()
}

func (m *Model) refreshDelta() {
	m.vp.SetContent(m.renderDeltaContent())
}

func (m Model) View() tea.View {
	v := tea.View{AltScreen: true}
	if !m.ready {
		return v
	}
	if len(m.commits) == 0 {
		v.SetContent("\n  No commits found in this repository.\n\n  Press q to quit.\n")
		return v
	}
	left := m.renderCommitList()
	right := lipgloss.JoinVertical(lipgloss.Left, m.renderDeltaHeader(), m.vp.View())
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	v.SetContent(lipgloss.JoinVertical(lipgloss.Left, body, m.renderFooter()))
	return v
}

func (m Model) listWidth() int {
	w := m.width * 2 / 5
	if w > 48 {
		w = 48
	}
	if w < 20 {
		w = 20
	}
	return w
}

func (m Model) listHeight() int {
	h := m.height - 2 // footer + spacing
	if h < 1 {
		h = 1
	}
	return h
}

func (m Model) deltaPaneSize() (w, h int) {
	w = m.width - m.listWidth() - 3 // separator + padding
	if w < 20 {
		w = 20
	}
	h = m.height - 4 // delta header (2) + footer (2)
	if h < 1 {
		h = 1
	}
	return w, h
}

func (m Model) selectedSHA() string {
	if len(m.commits) == 0 {
		return ""
	}
	return m.commits[m.selected].SHA
}

func (m Model) footerHelp() string {
	dim := lipgloss.NewStyle().Faint(true)
	bold := lipgloss.NewStyle().Bold(true)
	sep := dim.Render(" · ")
	return bold.Render("j/k") + dim.Render(" commits") + sep +
		bold.Render("pgup/pgdn") + dim.Render(" scroll delta") + sep +
		bold.Render("q") + dim.Render(" quit") + sep +
		dim.Render(fmt.Sprintf("%d/%d", m.selected+1, len(m.commits)))
}
