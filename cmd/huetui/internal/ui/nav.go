package ui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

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

// typingPage is a page with a text field. Pasted text arrives as its own
// message rather than as key presses, so the dashboard hands it straight
// to the field being typed in; activeInput returns nil when there's none.
type typingPage interface {
	activeInput() *textinput.Model
}

// pushMsg asks Model to push a new page on top of the stack, then run
// then (if non-nil) once the page is actually on the stack. then is for
// a page that needs an async kickoff fetch right after being pushed
// (e.g. an info view's on-demand extra fetch) -- running it only after
// the append, in the same Update call, avoids a race against the result
// arriving before the page exists to receive it.
type pushMsg struct {
	page page
	then tea.Cmd
}

func push(p page) tea.Cmd {
	return pushWith(p, nil)
}

func pushWith(p page, then tea.Cmd) tea.Cmd {
	return func() tea.Msg { return pushMsg{page: p, then: then} }
}

// popMsg asks Model to pop the current page off the stack, returning to
// whatever was pushed before it. Model ignores it if the stack is down
// to its one permanent entry (the tab bar).
type popMsg struct{}

func pop() tea.Msg { return popMsg{} }

// pageChromeRows is how many of a page's WindowSizeMsg height rows it
// can't use: the main pane's frame (6) plus mainContent's title and the
// blank line under it (2).
const pageChromeRows = 8

// scrollWindow picks which of n list rows to show in budget lines,
// keeping focus visible (and roughly centered). A budget of 0 -- a page
// that hasn't been told its size -- shows everything.
func scrollWindow(n, focus, budget int) (start, end int) {
	if budget <= 0 || n <= budget {
		return 0, n
	}
	start = max(0, min(focus-budget/2, n-budget))
	return start, start + budget
}
