package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/config"
	"github.com/dipak/torem/internal/model"
	"github.com/dipak/torem/internal/notify"
	"github.com/dipak/torem/internal/store"
)

type activeTab int

const (
	tabDashboard activeTab = iota
	tabTodos
	tabNotes
	tabAlarms
	tabReminders
)

type modalKind int

const (
	modalNone modalKind = iota
	modalTodoForm
	modalNoteForm
	modalAlarmForm
	modalReminderForm
	modalHelp
)

type toastKind int

const (
	toastInfo toastKind = iota
	toastWarn
	toastAlert
)

type tickMsg time.Time
type editorDoneMsg struct{ err error }

type Model struct {
	store *store.Store
	cfg   config.Config

	width  int
	height int

	tab activeTab

	ctx       model.DailyContext
	todos     []model.Todo
	notes     []model.Note
	alarms    []model.Alarm
	reminders []model.Reminder

	dashCursor     int
	todoCursor     int
	noteCursor     int
	alarmCursor    int
	reminderCursor int

	todoFilter  todoFilter
	searching   bool
	searchQuery string

	noteVP          viewport.Model
	lastNoteKey     string
	noteFocusReader bool

	modal       modalKind
	editingID   string
	formFocus   int
	titleInput  textinput.Model
	metaInput   textinput.Model // due date for todo, tags for note
	tagsInput   textinput.Model // tags for todo
	prioValue   model.Priority
	alarmSound  bool
	bodyArea         textarea.Model
	toast            string
	toastKind        toastKind
	toastExpiry      time.Time
	pendingDeleteID  string
	pendingDeleteExp time.Time
}

func Run(s *store.Store) error {
	m := newModel(s)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func newModel(s *store.Store) Model {
	cfg := config.Load()
	ApplyTheme(cfg.Theme, cfg.Transparent)

	ti := newStyledTextInput("Title...", 200)
	mi := newStyledTextInput("", 120)
	tgi := newStyledTextInput("tags (comma-separated)", 120)

	ba := textarea.New()
	ba.Placeholder = "Markdown notes / details..."
	ba.SetHeight(6)
	ba.ShowLineNumbers = false
	styleTextArea(&ba)

	vp := viewport.New(60, 16)

	m := Model{
		store:      s,
		cfg:        cfg,
		width:      100,
		height:     32,
		tab:        tabDashboard,
		titleInput: ti,
		metaInput:  mi,
		tagsInput:  tgi,
		bodyArea:   ba,
		prioValue:  model.PriorityMedium,
		noteVP:     vp,
	}
	m.reloadData()
	return m
}

func (m *Model) reloadData() {
	if ctx, err := m.store.BuildDailyContext(); err == nil {
		m.ctx = ctx
	}
	if todos, err := m.store.ListTodos(); err == nil {
		m.todos = todos
	}
	if notes, err := m.store.ListNotes(); err == nil {
		m.notes = notes
	}
	if alarms, err := m.store.ListAlarms(); err == nil {
		m.alarms = alarms
	}
	if reminders, err := m.store.ListReminders(); err == nil {
		m.reminders = reminders
	}
	m.clampCursors()
	m.syncNoteViewport()
}

func (m *Model) clampCursors() {
	focus := buildFocusTodos(m.ctx)
	if len(focus) == 0 {
		m.dashCursor = 0
	} else if m.dashCursor >= len(focus) {
		m.dashCursor = len(focus) - 1
	}

	ft := filterTodos(m.todos, m.todoFilter, m.searchQuery)
	if len(ft) == 0 {
		m.todoCursor = 0
	} else if m.todoCursor >= len(ft) {
		m.todoCursor = len(ft) - 1
	}

	fn := filterNotes(m.notes, m.searchQuery)
	if len(fn) == 0 {
		m.noteCursor = 0
	} else if m.noteCursor >= len(fn) {
		m.noteCursor = len(fn) - 1
	}

	if len(m.alarms) == 0 {
		m.alarmCursor = 0
	} else if m.alarmCursor >= len(m.alarms) {
		m.alarmCursor = len(m.alarms) - 1
	}

	if len(m.reminders) == 0 {
		m.reminderCursor = 0
	} else if m.reminderCursor >= len(m.reminders) {
		m.reminderCursor = len(m.reminders) - 1
	}
}

func (m *Model) syncNoteViewport() {
	fn := filterNotes(m.notes, m.searchQuery)
	rightW := max(28, m.width-max(30, m.width*36/100)-10)
	paneH := max(4, m.height-21)
	m.noteVP.Width = rightW
	m.noteVP.Height = paneH
	if len(fn) > 0 && m.noteCursor >= 0 && m.noteCursor < len(fn) {
		n := fn[m.noteCursor]
		key := fmt.Sprintf("%s:%d:%d", n.ID, n.UpdatedAt.UnixNano(), rightW)
		if key == m.lastNoteKey {
			return
		}
		m.lastNoteKey = key
		body := strings.TrimSpace(n.Body)
		if body == "" {
			m.noteVP.SetContent(styleMuted.Render("(empty note — press 'e' to edit or 'E' to open in $EDITOR)"))
		} else {
			m.noteVP.SetContent(renderMarkdown(body, rightW))
		}
		m.noteVP.GotoTop()
	} else {
		m.lastNoteKey = ""
		m.noteVP.SetContent("")
	}
}

func (m *Model) setToast(msg string) {
	m.toast = msg
	m.toastKind = toastInfo
	m.toastExpiry = time.Now().Add(3 * time.Second)
}

func (m *Model) setWarnToast(msg string) {
	m.toast = msg
	m.toastKind = toastWarn
	m.toastExpiry = time.Now().Add(3 * time.Second)
}

func (m *Model) setAlertToast(msg string) {
	m.toast = msg
	m.toastKind = toastAlert
	m.toastExpiry = time.Now().Add(15 * time.Second)
}

func (m *Model) confirmDelete(id string) bool {
	now := time.Now()
	if m.pendingDeleteID == id && now.Before(m.pendingDeleteExp) {
		m.pendingDeleteID = ""
		return true
	}
	m.pendingDeleteID = id
	m.pendingDeleteExp = now.Add(3 * time.Second)
	m.setWarnToast("Press 'd' again to confirm delete (Esc to cancel)")
	return false
}

func tickCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.syncNoteViewport()
		return m, nil

	case tickMsg:
		if m.modal == modalNone && !m.searching {
			m.reloadData()
			m.checkAlarmsNow()
			m.checkRemindersNow()
		}
		if m.toast != "" && time.Now().After(m.toastExpiry) {
			m.toast = ""
		}
		return m, tickCmd()

	case editorDoneMsg:
		m.reloadData()
		if msg.err != nil {
			m.setToast("Editor error: " + msg.err.Error())
		} else {
			m.setToast("Reloaded from $EDITOR")
		}
		return m, nil

	case tea.MouseMsg:
		if m.modal == modalNone && m.tab == tabNotes {
			var cmd tea.Cmd
			m.noteVP, cmd = m.noteVP.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.KeyMsg:
		if m.modal != modalNone {
			return m.updateModal(msg)
		}
		if m.searching {
			return m.updateSearch(msg)
		}
		return m.updateMain(msg)
	}

	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "enter":
		m.searching = false
		m.clampCursors()
		m.syncNoteViewport()
	case "backspace":
		if len(m.searchQuery) > 0 {
			r := []rune(m.searchQuery)
			m.searchQuery = string(r[:len(r)-1])
			m.clampCursors()
			m.syncNoteViewport()
		}
	default:
		if len(msg.Runes) > 0 {
			m.searchQuery += string(msg.Runes)
			m.clampCursors()
			m.syncNoteViewport()
		}
	}
	return m, nil
}

func (m Model) updateMain(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "1":
		m.tab = tabDashboard
		m.searchQuery = ""
		return m, nil
	case "2":
		m.tab = tabTodos
		m.searchQuery = ""
		m.clampCursors()
		return m, nil
	case "3":
		m.tab = tabNotes
		m.searchQuery = ""
		m.clampCursors()
		m.syncNoteViewport()
		return m, nil
	case "4":
		m.tab = tabAlarms
		m.searchQuery = ""
		m.clampCursors()
		return m, nil
	case "5":
		m.tab = tabReminders
		m.searchQuery = ""
		m.clampCursors()
		return m, nil
	case "tab":
		m.tab = (m.tab + 1) % 5
		m.searchQuery = ""
		m.clampCursors()
		m.syncNoteViewport()
		return m, nil
	case "shift+tab":
		m.tab = (m.tab + 4) % 5
		m.searchQuery = ""
		m.clampCursors()
		m.syncNoteViewport()
		return m, nil
	case "esc":
		m.toast = ""
		m.pendingDeleteID = ""
		if m.tab == tabNotes && m.noteFocusReader {
			m.noteFocusReader = false
		}
		return m, nil
	case "?":
		m.modal = modalHelp
		return m, nil
	case "s", "ctrl+r":
		m.reloadData()
		m.setToast("Synced with disk")
		return m, nil
	case "t":
		m.cfg.Theme = NextThemeName(m.cfg.Theme)
		theme := ApplyTheme(m.cfg.Theme, m.cfg.Transparent)
		_ = config.Save(m.cfg)
		m.refreshInputStyles()
		m.lastNoteKey = ""
		m.syncNoteViewport()
		mode := "Solid"
		if m.cfg.Transparent {
			mode = "Transparent"
		}
		m.setToast(fmt.Sprintf("Theme: %s (%s)", theme.Label, mode))
		return m, nil
	case "T":
		m.cfg.Transparent = !m.cfg.Transparent
		theme := ApplyTheme(m.cfg.Theme, m.cfg.Transparent)
		_ = config.Save(m.cfg)
		m.refreshInputStyles()
		m.lastNoteKey = ""
		m.syncNoteViewport()
		mode := "Solid"
		if m.cfg.Transparent {
			mode = "Transparent"
		}
		m.setToast(fmt.Sprintf("Background: %s (%s)", mode, theme.Label))
		return m, nil
	case "/":
		if m.tab == tabTodos || m.tab == tabNotes {
			m.searching = true
		}
		return m, nil
	case "a":
		if m.tab == tabAlarms {
			m.openAlarmModal(nil)
		} else if m.tab == tabReminders {
			m.openReminderModal(nil)
		} else if m.tab == tabNotes {
			m.openNoteModal(nil)
		} else {
			m.openTodoModal(nil)
		}
		return m, nil
	case "A":
		m.openAlarmModal(nil)
		return m, nil
	case "r", "R":
		m.openReminderModal(nil)
		return m, nil
	case "n":
		m.openNoteModal(nil)
		return m, nil
	}

	switch m.tab {
	case tabDashboard:
		return m.updateDashboardKey(msg)
	case tabTodos:
		return m.updateTodosKey(msg)
	case tabNotes:
		return m.updateNotesKey(msg)
	case tabAlarms:
		return m.updateAlarmsKey(msg)
	case tabReminders:
		return m.updateRemindersKey(msg)
	}
	return m, nil
}

func (m Model) updateDashboardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	focus := buildFocusTodos(m.ctx)
	switch msg.String() {
	case "j", "down":
		if m.dashCursor < len(focus)-1 {
			m.dashCursor++
		}
	case "k", "up":
		if m.dashCursor > 0 {
			m.dashCursor--
		}
	case " ", "x":
		if len(focus) > 0 && m.dashCursor < len(focus) {
			t, err := m.store.ToggleTodoDone(focus[m.dashCursor].ID)
			if err == nil {
				m.reloadData()
				m.setToast("Updated: " + truncate(t.Title, 28))
			}
		}
	case "enter":
		m.tab = tabTodos
	}
	return m, nil
}

func (m Model) updateTodosKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	ft := filterTodos(m.todos, m.todoFilter, m.searchQuery)
	switch msg.String() {
	case "j", "down":
		if m.todoCursor < len(ft)-1 {
			m.todoCursor++
		}
	case "k", "up":
		if m.todoCursor > 0 {
			m.todoCursor--
		}
	case "f":
		m.todoFilter = (m.todoFilter + 1) % 4
		m.clampCursors()
	case " ", "x":
		if len(ft) > 0 && m.todoCursor < len(ft) {
			t, err := m.store.ToggleTodoDone(ft[m.todoCursor].ID)
			if err == nil {
				m.reloadData()
				state := "reopened"
				if t.IsDone() {
					state = "completed"
				}
				m.setToast("Todo " + state)
			}
		}
	case "p":
		if len(ft) > 0 && m.todoCursor < len(ft) {
			t := ft[m.todoCursor]
			t.Priority = nextPriority(t.Priority)
			if _, err := m.store.UpdateTodo(t); err == nil {
				m.reloadData()
				m.setToast("Priority -> " + string(t.Priority))
			}
		}
	case "e":
		if len(ft) > 0 && m.todoCursor < len(ft) {
			t := ft[m.todoCursor]
			m.openTodoModal(&t)
		}
	case "E":
		if len(ft) > 0 && m.todoCursor < len(ft) {
			return m, openInEditorCmd(ft[m.todoCursor].FilePath)
		}
	case "d":
		if len(ft) > 0 && m.todoCursor < len(ft) {
			id := ft[m.todoCursor].ID
			if m.confirmDelete(id) {
				if err := m.store.DeleteTodo(id); err == nil {
					m.reloadData()
					m.setToast("Deleted todo")
				}
			}
		}
	}
	return m, nil
}

func (m Model) updateNotesKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	fn := filterNotes(m.notes, m.searchQuery)
	switch msg.String() {
	case "l", "right", "enter":
		if len(fn) > 0 {
			m.noteFocusReader = true
		}
	case "h", "left", "esc":
		m.noteFocusReader = false
	case "j", "down":
		if m.noteFocusReader {
			m.noteVP.ScrollDown(1)
		} else if m.noteCursor < len(fn)-1 {
			m.noteCursor++
			m.syncNoteViewport()
		}
	case "k", "up":
		if m.noteFocusReader {
			m.noteVP.ScrollUp(1)
		} else if m.noteCursor > 0 {
			m.noteCursor--
			m.syncNoteViewport()
		}
	case "J":
		m.noteVP.ScrollDown(3)
	case "K":
		m.noteVP.ScrollUp(3)
	case " ":
		if m.noteFocusReader {
			m.noteVP.HalfPageDown()
		}
	case "g":
		if m.noteFocusReader {
			m.noteVP.GotoTop()
		}
	case "G":
		if m.noteFocusReader {
			m.noteVP.GotoBottom()
		}
	case "pgdown", "ctrl+d":
		m.noteVP.HalfPageDown()
	case "pgup", "ctrl+u":
		m.noteVP.HalfPageUp()
	case "p":
		if len(fn) > 0 && m.noteCursor < len(fn) {
			n := fn[m.noteCursor]
			n.Pinned = !n.Pinned
			if _, err := m.store.UpdateNote(n); err == nil {
				m.reloadData()
				if n.Pinned {
					m.setToast("Pinned note")
				} else {
					m.setToast("Unpinned note")
				}
			}
		}
	case "e":
		if len(fn) > 0 && m.noteCursor < len(fn) {
			n := fn[m.noteCursor]
			m.openNoteModal(&n)
		}
	case "E":
		if len(fn) > 0 && m.noteCursor < len(fn) {
			return m, openInEditorCmd(fn[m.noteCursor].FilePath)
		}
	case "d":
		if len(fn) > 0 && m.noteCursor < len(fn) {
			id := fn[m.noteCursor].ID
			if m.confirmDelete(id) {
				if err := m.store.DeleteNote(id); err == nil {
					m.reloadData()
					m.setToast("Deleted note")
				}
			}
		}
	}
	return m, nil
}

func (m *Model) checkAlarmsNow() {
	now := time.Now()
	today := now.Local().Format("2006-01-02")
	for _, a := range m.alarms {
		if a.ShouldFireAt(now) {
			_ = notify.SendUrgent("⏰ Alarm: "+a.Title, fmt.Sprintf("Scheduled for %s", a.Time), a.Sound)
			_, _ = m.store.MarkAlarmFired(a.ID, today)
			m.setAlertToast("⏰ ALARM: " + a.Title + " (Esc to dismiss)")
			m.reloadData()
			break
		}
	}
}

func (m Model) updateAlarmsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		if m.alarmCursor < len(m.alarms)-1 {
			m.alarmCursor++
		}
	case "k", "up":
		if m.alarmCursor > 0 {
			m.alarmCursor--
		}
	case " ", "x":
		if len(m.alarms) > 0 && m.alarmCursor < len(m.alarms) {
			a, err := m.store.ToggleAlarm(m.alarms[m.alarmCursor].ID)
			if err == nil {
				m.reloadData()
				state := "disabled"
				if a.Enabled {
					state = "enabled"
				}
				m.setToast("Alarm " + state)
			}
		}
	case "e":
		if len(m.alarms) > 0 && m.alarmCursor < len(m.alarms) {
			a := m.alarms[m.alarmCursor]
			m.openAlarmModal(&a)
		}
	case "E":
		if len(m.alarms) > 0 && m.alarmCursor < len(m.alarms) {
			return m, openInEditorCmd(m.alarms[m.alarmCursor].FilePath)
		}
	case "d":
		if len(m.alarms) > 0 && m.alarmCursor < len(m.alarms) {
			id := m.alarms[m.alarmCursor].ID
			if m.confirmDelete(id) {
				if err := m.store.DeleteAlarm(id); err == nil {
					m.reloadData()
					m.setToast("Deleted alarm")
				}
			}
		}
	}
	return m, nil
}

func (m *Model) checkRemindersNow() {
	now := time.Now()
	for _, r := range m.reminders {
		if r.ShouldFireAt(now) {
			_ = notify.SendUrgent("🔔 Reminder: "+r.Title, fmt.Sprintf("Due at %s", r.RemindAt.Local().Format("15:04")), r.Sound)
			_, _ = m.store.MarkReminderFired(r.ID)
			m.setAlertToast("🔔 REMINDER: " + r.Title + " (Esc to dismiss)")
			m.reloadData()
			break
		}
	}
}

func (m Model) updateRemindersKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		if m.reminderCursor < len(m.reminders)-1 {
			m.reminderCursor++
		}
	case "k", "up":
		if m.reminderCursor > 0 {
			m.reminderCursor--
		}
	case " ", "x":
		if len(m.reminders) > 0 && m.reminderCursor < len(m.reminders) {
			r, err := m.store.ToggleReminderDone(m.reminders[m.reminderCursor].ID)
			if err == nil {
				m.reloadData()
				state := "reopened"
				if r.Completed {
					state = "completed"
				}
				m.setToast("Reminder " + state)
			}
		}
	case "e":
		if len(m.reminders) > 0 && m.reminderCursor < len(m.reminders) {
			r := m.reminders[m.reminderCursor]
			m.openReminderModal(&r)
		}
	case "E":
		if len(m.reminders) > 0 && m.reminderCursor < len(m.reminders) {
			return m, openInEditorCmd(m.reminders[m.reminderCursor].FilePath)
		}
	case "d":
		if len(m.reminders) > 0 && m.reminderCursor < len(m.reminders) {
			id := m.reminders[m.reminderCursor].ID
			if m.confirmDelete(id) {
				if err := m.store.DeleteReminder(id); err == nil {
					m.reloadData()
					m.setToast("Deleted reminder")
				}
			}
		}
	}
	return m, nil
}

func (m *Model) openTodoModal(existing *model.Todo) {
	m.modal = modalTodoForm
	m.formFocus = 0
	m.titleInput.SetValue("")
	m.metaInput.SetValue("")
	m.metaInput.Placeholder = "Due date (YYYY-MM-DD, optional)"
	m.tagsInput.SetValue("")
	m.bodyArea.SetValue("")
	m.prioValue = model.PriorityMedium
	m.editingID = ""

	if existing != nil {
		m.editingID = existing.ID
		m.titleInput.SetValue(existing.Title)
		if existing.Due != nil {
			m.metaInput.SetValue(existing.Due.Local().Format("2006-01-02"))
		}
		m.tagsInput.SetValue(strings.Join(existing.Tags, ", "))
		m.bodyArea.SetValue(existing.Body)
		m.prioValue = existing.Priority
	}
	m.syncFormFocus()
}

func (m *Model) openNoteModal(existing *model.Note) {
	m.modal = modalNoteForm
	m.formFocus = 0
	m.titleInput.SetValue("")
	m.metaInput.SetValue("")
	m.metaInput.Placeholder = "Tags (comma-separated, optional)"
	m.bodyArea.SetValue("")
	m.editingID = ""

	if existing != nil {
		m.editingID = existing.ID
		m.titleInput.SetValue(existing.Title)
		m.metaInput.SetValue(strings.Join(existing.Tags, ", "))
		m.bodyArea.SetValue(existing.Body)
	}
	m.syncFormFocus()
}

func (m *Model) openAlarmModal(existing *model.Alarm) {
	m.modal = modalAlarmForm
	m.formFocus = 0
	m.titleInput.SetValue("")
	m.metaInput.SetValue("")
	m.metaInput.Placeholder = "Time (24h HH:MM, e.g. 07:30)"
	m.tagsInput.SetValue("daily")
	m.tagsInput.Placeholder = "Days (daily, weekdays, mon,wed,fri, or once)"
	m.alarmSound = true
	m.editingID = ""

	if existing != nil {
		m.editingID = existing.ID
		m.titleInput.SetValue(existing.Title)
		m.metaInput.SetValue(existing.Time)
		m.tagsInput.SetValue(strings.Join(existing.Days, ", "))
		m.alarmSound = existing.Sound
	}
	m.syncFormFocus()
}

func (m *Model) openReminderModal(existing *model.Reminder) {
	m.modal = modalReminderForm
	m.formFocus = 0
	m.titleInput.SetValue("")
	m.metaInput.SetValue("")
	m.metaInput.Placeholder = "When (e.g. 'in 30m', '14:30', '2026-12-28 14:30')"
	m.tagsInput.SetValue("")
	m.tagsInput.Placeholder = "Tags (comma-separated, optional)"
	m.alarmSound = true
	m.editingID = ""

	if existing != nil {
		m.editingID = existing.ID
		m.titleInput.SetValue(existing.Title)
		m.metaInput.SetValue(existing.RemindAt.Local().Format("2006-01-02 15:04"))
		m.tagsInput.SetValue(strings.Join(existing.Tags, ", "))
		m.alarmSound = existing.Sound
	}
	m.syncFormFocus()
}

func (m *Model) syncFormFocus() {
	m.titleInput.Blur()
	m.metaInput.Blur()
	m.tagsInput.Blur()
	m.bodyArea.Blur()

	if m.modal == modalTodoForm {
		switch m.formFocus {
		case 0:
			m.titleInput.Focus()
		case 1:
			m.metaInput.Focus()
		case 2:
			m.tagsInput.Focus()
		case 3:
			m.bodyArea.Focus()
		}
	} else if m.modal == modalNoteForm {
		switch m.formFocus {
		case 0:
			m.titleInput.Focus()
		case 1:
			m.metaInput.Focus()
		case 2:
			m.bodyArea.Focus()
		}
	} else if m.modal == modalAlarmForm || m.modal == modalReminderForm {
		switch m.formFocus {
		case 0:
			m.titleInput.Focus()
		case 1:
			m.metaInput.Focus()
		case 2:
			m.tagsInput.Focus()
		}
	}
}

func (m Model) updateModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.modal == modalHelp {
		switch msg.String() {
		case "esc", "?", "enter", "q":
			m.modal = modalNone
		}
		return m, nil
	}

	maxFields := 3
	if m.modal == modalTodoForm {
		maxFields = 4
	}

	switch msg.String() {
	case "esc":
		m.modal = modalNone
		return m, nil
	case "tab":
		m.formFocus = (m.formFocus + 1) % maxFields
		m.syncFormFocus()
		return m, nil
	case "shift+tab":
		m.formFocus = (m.formFocus - 1 + maxFields) % maxFields
		m.syncFormFocus()
		return m, nil
	case "ctrl+p":
		if m.modal == modalTodoForm {
			m.prioValue = nextPriority(m.prioValue)
			return m, nil
		}
	case "ctrl+o":
		if m.modal == modalAlarmForm || m.modal == modalReminderForm {
			m.alarmSound = !m.alarmSound
			return m, nil
		}
	case "ctrl+s":
		return m.saveModal()
	}

	// Allow Enter on non-textarea fields to advance or save if on single-line
	if msg.String() == "enter" && m.formFocus < maxFields-1 {
		m.formFocus++
		m.syncFormFocus()
		return m, nil
	} else if msg.String() == "enter" && (m.modal == modalAlarmForm || m.modal == modalReminderForm) && m.formFocus == maxFields-1 {
		return m.saveModal()
	}

	var cmd tea.Cmd
	if m.modal == modalTodoForm {
		switch m.formFocus {
		case 0:
			m.titleInput, cmd = m.titleInput.Update(msg)
		case 1:
			m.metaInput, cmd = m.metaInput.Update(msg)
		case 2:
			m.tagsInput, cmd = m.tagsInput.Update(msg)
		case 3:
			m.bodyArea, cmd = m.bodyArea.Update(msg)
		}
	} else if m.modal == modalAlarmForm || m.modal == modalReminderForm {
		switch m.formFocus {
		case 0:
			m.titleInput, cmd = m.titleInput.Update(msg)
		case 1:
			m.metaInput, cmd = m.metaInput.Update(msg)
		case 2:
			m.tagsInput, cmd = m.tagsInput.Update(msg)
		}
	} else {
		switch m.formFocus {
		case 0:
			m.titleInput, cmd = m.titleInput.Update(msg)
		case 1:
			m.metaInput, cmd = m.metaInput.Update(msg)
		case 2:
			m.bodyArea, cmd = m.bodyArea.Update(msg)
		}
	}
	return m, cmd
}

func (m Model) saveModal() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(m.titleInput.Value())
	if title == "" {
		m.setToast("Title cannot be empty")
		return m, nil
	}

	if m.modal == modalTodoForm {
		var due *time.Time
		if dueStr := strings.TrimSpace(m.metaInput.Value()); dueStr != "" {
			t, err := time.ParseInLocation("2006-01-02", dueStr, time.Local)
			if err != nil {
				m.setToast("Due date must be YYYY-MM-DD")
				return m, nil
			}
			eod := time.Date(t.Year(), t.Month(), t.Day(), 18, 0, 0, 0, time.Local)
			due = &eod
		}
		tags := parseTags(m.tagsInput.Value())
		if m.editingID == "" {
			_, err := m.store.CreateTodo(model.Todo{
				Title:    title,
				Priority: m.prioValue,
				Due:      due,
				Tags:     tags,
				Body:     m.bodyArea.Value(),
			})
			if err != nil {
				m.setToast("Error: " + err.Error())
				return m, nil
			}
			m.setToast("Created todo")
		} else {
			existing, err := m.store.GetTodo(m.editingID)
			if err == nil {
				existing.Title = title
				existing.Priority = m.prioValue
				existing.Due = due
				existing.Tags = tags
				existing.Body = m.bodyArea.Value()
				_, _ = m.store.UpdateTodo(existing)
				m.setToast("Updated todo")
			}
		}
	} else if m.modal == modalNoteForm {
		tags := parseTags(m.metaInput.Value())
		if m.editingID == "" {
			_, err := m.store.CreateNote(model.Note{
				Title: title,
				Tags:  tags,
				Body:  m.bodyArea.Value(),
			})
			if err != nil {
				m.setToast("Error: " + err.Error())
				return m, nil
			}
			m.setToast("Created note")
		} else {
			existing, err := m.store.GetNote(m.editingID)
			if err == nil {
				existing.Title = title
				existing.Tags = tags
				existing.Body = m.bodyArea.Value()
				_, _ = m.store.UpdateNote(existing)
				m.setToast("Updated note")
			}
		}
	} else if m.modal == modalAlarmForm {
		timeStr := strings.TrimSpace(m.metaInput.Value())
		days := parseTags(m.tagsInput.Value())
		if len(days) == 0 {
			days = []string{"daily"}
		}
		if m.editingID == "" {
			_, err := m.store.CreateAlarm(model.Alarm{
				Title:   title,
				Time:    timeStr,
				Days:    days,
				Enabled: true,
				Sound:   m.alarmSound,
			})
			if err != nil {
				m.setToast("Error: " + err.Error())
				return m, nil
			}
			m.setToast("Created alarm for " + timeStr)
		} else {
			existing, err := m.store.GetAlarm(m.editingID)
			if err == nil {
				existing.Title = title
				existing.Time = timeStr
				existing.Days = days
				existing.Sound = m.alarmSound
				if _, err := m.store.UpdateAlarm(existing); err != nil {
					m.setToast("Error: " + err.Error())
					return m, nil
				}
				m.setToast("Updated alarm")
			}
		}
	} else if m.modal == modalReminderForm {
		when, err := store.ParseReminderTime(m.metaInput.Value(), time.Now())
		if err != nil {
			m.setToast("Error: " + err.Error())
			return m, nil
		}
		tags := parseTags(m.tagsInput.Value())
		if m.editingID == "" {
			_, err := m.store.CreateReminder(model.Reminder{
				Title:    title,
				RemindAt: when,
				Tags:     tags,
				Sound:    m.alarmSound,
			})
			if err != nil {
				m.setToast("Error: " + err.Error())
				return m, nil
			}
			m.setToast("Created reminder for " + when.Local().Format("Jan 02 15:04"))
		} else {
			existing, err := m.store.GetReminder(m.editingID)
			if err == nil {
				existing.Title = title
				existing.RemindAt = when
				existing.Tags = tags
				existing.Sound = m.alarmSound
				existing.Fired = false
				if _, err := m.store.UpdateReminder(existing); err != nil {
					m.setToast("Error: " + err.Error())
					return m, nil
				}
				m.setToast("Updated reminder")
			}
		}
	}

	m.modal = modalNone
	m.reloadData()
	return m, nil
}

func (m Model) View() string {
	header := m.renderHeader()
	var body string
	switch m.tab {
	case tabDashboard:
		body = renderDashboard(m.ctx, m.dashCursor, m.width-2, m.height-4)
	case tabTodos:
		ft := filterTodos(m.todos, m.todoFilter, m.searchQuery)
		body = renderTodosView(ft, m.todoCursor, m.todoFilter, m.searchQuery, m.searching, m.width-2, m.height-4)
	case tabNotes:
		fn := filterNotes(m.notes, m.searchQuery)
		body = renderNotesView(fn, m.noteCursor, m.searchQuery, m.searching, m.noteFocusReader, m.noteVP, m.width-2, m.height-4)
	case tabAlarms:
		body = renderAlarmsView(m.alarms, m.alarmCursor, m.width-2, m.height-4)
	case tabReminders:
		body = renderRemindersView(m.reminders, m.reminderCursor, m.width-2, m.height-4)
	}

	footer := m.renderFooter()
	screen := lipgloss.JoinVertical(lipgloss.Left, header, "", body, footer)

	if m.modal != modalNone {
		overlay := m.renderModal()
		if !m.cfg.Transparent {
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlay,
				lipgloss.WithWhitespaceBackground(colBg),
			)
		}
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlay)
	}
	rendered := lipgloss.NewStyle().Padding(0, 1).Render(screen)
	if !m.cfg.Transparent {
		return lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, rendered,
			lipgloss.WithWhitespaceBackground(colBg),
		)
	}
	return rendered
}

func (m Model) renderHeader() string {
	brand := styleBrand.Render("✦ torem")
	tabs := []struct {
		t     activeTab
		label string
	}{
		{tabDashboard, "1 Today"},
		{tabTodos, "2 Todos"},
		{tabNotes, "3 Notes"},
		{tabAlarms, "4 Alarms"},
		{tabReminders, "5 Reminders"},
	}
	var tabViews []string
	for _, tb := range tabs {
		if m.tab == tb.t {
			tabViews = append(tabViews, styleTabActive.Render(tb.label))
		} else {
			tabViews = append(tabViews, styleTabInactive.Render(tb.label))
		}
	}
	right := lipgloss.NewStyle().Foreground(colTeal).Render("● ") +
		styleMuted.Render("MCP + MD")
	left := lipgloss.JoinHorizontal(lipgloss.Center, append([]string{brand, "  "}, tabViews...)...)
	innerW := max(40, m.width-4)
	gap := max(1, innerW-lipgloss.Width(left)-lipgloss.Width(right)-2)
	return styleHeaderBar.Width(innerW).Render(left + strings.Repeat(" ", gap) + right)
}

func (m Model) renderFooter() string {
	if m.toast != "" {
		switch m.toastKind {
		case toastAlert:
			return styleAlertToast.Render(m.toast)
		case toastWarn:
			return styleWarnToast.Render("! " + m.toast)
		default:
			return styleToast.Render("✓ " + m.toast)
		}
	}
	hints := "1-5 tabs  •  a todo  •  n note  •  A alarm  •  r reminder  •  s sync  •  t theme  •  ? help  •  q quit"
	if m.tab == tabTodos {
		hints = "Space toggle  •  p priority  •  f filter  •  / search  •  a new  •  e edit  •  E $EDITOR  •  d del  •  ? help"
	} else if m.tab == tabNotes {
		if m.noteFocusReader {
			hints = "j/k scroll  •  Space/PgDn page  •  g/G top/bot  •  h/Esc back to list  •  e edit  •  E $EDITOR"
		} else {
			hints = "Enter/l read note  •  J/K scroll  •  p pin  •  / search  •  n new  •  e edit  •  d del"
		}
	} else if m.tab == tabAlarms {
		hints = "Space toggle ON/OFF  •  a/A new alarm  •  e edit  •  E $EDITOR  •  d del  •  ? help"
	} else if m.tab == tabReminders {
		hints = "Space toggle done  •  a/r new reminder  •  e edit  •  E $EDITOR  •  d del  •  ? help"
	}
	return styleStatusBar.Width(max(40, m.width-2)).Render(hints)
}

func (m Model) fieldLabel(idx int, label string) string {
	if m.formFocus == idx {
		return lipgloss.NewStyle().Foreground(colLavender).Bold(true).Render("▸ " + label)
	}
	return styleMuted.Render("  " + label)
}

func (m Model) renderModal() string {
	w := min(72, max(44, m.width-8))
	if m.modal == modalHelp {
		help := strings.Join([]string{
			styleSectionTitle.Render("✦ Torem Keyboard Shortcuts"),
			"",
			"Navigation",
			"  1..5 / Tab           Switch Today / Todos / Notes / Alarms / Reminders",
			"  j / k / Up / Down    Move selection",
			"  /                    Search Todos or Notes",
			"  s / Ctrl+R           Reload from disk (AI changes)",
			"  t / T                Cycle theme / Toggle transparent bg",
			"",
			"Actions",
			"  a / n / A / r        New Todo (or tab item) / Note / Alarm / Reminder",
			"  Space / x          Toggle Todo done",
			"  p                  Cycle Todo priority / Pin Note",
			"  f                  Cycle Todo filter (All/Active/Done/High+)",
			"  e                  Edit selected item in TUI",
			"  E                  Open underlying .md file in $EDITOR",
			"  d                  Delete selected item",
			"  q                  Quit",
			"",
			styleMuted.Render("Press Esc or ? to close"),
		}, "\n")
		return styleModal.Width(w).Render(help)
	}

	if m.modal == modalTodoForm {
		heading := "New Todo"
		if m.editingID != "" {
			heading = "Edit Todo"
		}
		content := lipgloss.JoinVertical(lipgloss.Left,
			styleSectionTitle.Render("✦ "+heading),
			styleMuted.Render("Tab: next field  •  Ctrl+P: cycle priority  •  Ctrl+S: save  •  Esc: cancel"),
			"",
			m.fieldLabel(0, "Title:"),
			m.titleInput.View(),
			"",
			fmt.Sprintf("Priority: %s   %s", renderPriorityBadge(m.prioValue), styleMuted.Render("(Ctrl+P to change)")),
			"",
			m.fieldLabel(1, "Due Date (YYYY-MM-DD):"),
			m.metaInput.View(),
			"",
			m.fieldLabel(2, "Tags (comma-separated):"),
			m.tagsInput.View(),
			"",
			m.fieldLabel(3, "Notes (Markdown):"),
			m.bodyArea.View(),
		)
		return styleModal.Width(w).Render(content)
	}

	if m.modal == modalAlarmForm {
		heading := "New Alarm"
		if m.editingID != "" {
			heading = "Edit Alarm"
		}
		soundText := lipgloss.NewStyle().Foreground(colMuted).Render("OFF")
		if m.alarmSound {
			soundText = lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("ON")
		}
		content := lipgloss.JoinVertical(lipgloss.Left,
			styleSectionTitle.Render("⏰ "+heading),
			styleMuted.Render("Tab: next field  •  Ctrl+O: toggle sound  •  Ctrl+S / Enter: save  •  Esc: cancel"),
			"",
			m.fieldLabel(0, "Title:"),
			m.titleInput.View(),
			"",
			m.fieldLabel(1, "Time (24h HH:MM):"),
			m.metaInput.View(),
			"",
			m.fieldLabel(2, "Repeat Days (daily, weekdays, mon,wed,fri, once):"),
			m.tagsInput.View(),
			"",
			fmt.Sprintf("Sound + Critical Notification: %s  %s", soundText, styleMuted.Render("(Ctrl+O to toggle)")),
		)
		return styleModal.Width(w).Render(content)
	}

	if m.modal == modalReminderForm {
		heading := "New Reminder"
		if m.editingID != "" {
			heading = "Edit Reminder"
		}
		soundText := lipgloss.NewStyle().Foreground(colMuted).Render("OFF")
		if m.alarmSound {
			soundText = lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("ON")
		}
		content := lipgloss.JoinVertical(lipgloss.Left,
			styleSectionTitle.Render("🔔 "+heading),
			styleMuted.Render("Tab: next field  •  Ctrl+O: toggle sound  •  Ctrl+S / Enter: save  •  Esc: cancel"),
			"",
			m.fieldLabel(0, "Title:"),
			m.titleInput.View(),
			"",
			m.fieldLabel(1, "When ('in 30m', '14:30', or 'YYYY-MM-DD HH:MM'):"),
			m.metaInput.View(),
			"",
			m.fieldLabel(2, "Tags (comma-separated, optional):"),
			m.tagsInput.View(),
			"",
			fmt.Sprintf("Sound + Critical Notification: %s  %s", soundText, styleMuted.Render("(Ctrl+O to toggle)")),
		)
		return styleModal.Width(w).Render(content)
	}

	heading := "New Note"
	if m.editingID != "" {
		heading = "Edit Note"
	}
	content := lipgloss.JoinVertical(lipgloss.Left,
		styleSectionTitle.Render("✦ "+heading),
		styleMuted.Render("Tab: next field  •  Ctrl+S: save  •  Esc: cancel"),
		"",
		m.fieldLabel(0, "Title:"),
		m.titleInput.View(),
		"",
		m.fieldLabel(1, "Tags (comma-separated):"),
		m.metaInput.View(),
		"",
		m.fieldLabel(2, "Body (Markdown):"),
		m.bodyArea.View(),
	)
	return styleModal.Width(w).Render(content)
}

func openInEditorCmd(filePath string) tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}
	c := exec.Command(editor, filePath)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorDoneMsg{err: err}
	})
}

func nextPriority(p model.Priority) model.Priority {
	switch p {
	case model.PriorityLow:
		return model.PriorityMedium
	case model.PriorityMedium:
		return model.PriorityHigh
	case model.PriorityHigh:
		return model.PriorityUrgent
	default:
		return model.PriorityLow
	}
}

func (m *Model) refreshInputStyles() {
	styleTextInput(&m.titleInput)
	styleTextInput(&m.metaInput)
	styleTextInput(&m.tagsInput)
	styleTextArea(&m.bodyArea)
}

func newStyledTextInput(placeholder string, charLimit int) textinput.Model {
	in := textinput.New()
	in.Placeholder = placeholder
	in.CharLimit = charLimit
	in.Prompt = "› "
	styleTextInput(&in)
	return in
}

func styleTextInput(in *textinput.Model) {
	in.PromptStyle = lipgloss.NewStyle().Foreground(colLavender)
	in.TextStyle = lipgloss.NewStyle().Foreground(colText)
	in.PlaceholderStyle = lipgloss.NewStyle().Foreground(colMuted)
	in.Cursor.Style = lipgloss.NewStyle().Foreground(colLavender)
}

func styleTextArea(ta *textarea.Model) {
	ta.Prompt = "│ "
	ta.FocusedStyle.Base = lipgloss.NewStyle()
	ta.FocusedStyle.Text = lipgloss.NewStyle().Foreground(colText)
	ta.FocusedStyle.Placeholder = lipgloss.NewStyle().Foreground(colMuted)
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(colLavender)
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.FocusedStyle.EndOfBuffer = lipgloss.NewStyle().Foreground(colMuted)

	ta.BlurredStyle.Base = lipgloss.NewStyle()
	ta.BlurredStyle.Text = lipgloss.NewStyle().Foreground(colSubtext)
	ta.BlurredStyle.Placeholder = lipgloss.NewStyle().Foreground(colMuted)
	ta.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(colOverlay)
	ta.BlurredStyle.CursorLine = lipgloss.NewStyle()
	ta.BlurredStyle.EndOfBuffer = lipgloss.NewStyle().Foreground(colMuted)
}

func parseTags(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(strings.TrimPrefix(p, "#"))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
