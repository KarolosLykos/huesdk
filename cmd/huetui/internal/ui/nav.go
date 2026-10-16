package ui

import tea "github.com/charmbracelet/bubbletea"

// page is one screen in the post-login navigation stack: the tab bar at
// the bottom of the stack, and anything pushed on top of it (a detail
// view, a nested member list, a create flow). Model owns the stack and
// forwards messages to its top entry; a page asks to be pushed on top of
// or popped off the stack by returning pushMsg/popMsg from a command,
// the same way tea.Quit itself works. Title feeds the breadcrumb shown
// in the app frame's header.
type page interface {
	Update(tea.Msg) (page, tea.Cmd)
	View() string
	Title() string
}

// pushMsg asks Model to push a new page on top of the stack.
type pushMsg struct{ page page }

func push(p page) tea.Cmd {
	return func() tea.Msg { return pushMsg{page: p} }
}

// popMsg asks Model to pop the current page off the stack, returning to
// whatever was pushed before it. Model ignores it if the stack is down
// to its one permanent entry (the tab bar).
type popMsg struct{}

func pop() tea.Msg { return popMsg{} }
