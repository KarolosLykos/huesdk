package ui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

// minDashboardWidth and minDashboardHeight gate the four-region layout
// (logo header, sidebar+main row, log strip) -- below this,
// dashboard.View() shows a "resize your terminal" message instead of
// cramming everything into too little space. Derived from the logo
// header (10 rows) + log pane (9 rows) + the smallest usable main content
// area (categoryPage's own ~10-row chrome plus a handful of visible
// table rows), plus one row of room for an 11-entry sidebar -- the
// sidebar's content budget is height-25 rows (see Resize). Tune here if
// a real terminal run finds the fit still too tight.
const (
	minDashboardWidth  = 105
	minDashboardHeight = 36
)

const (
	// Fits the longest entry, "▸ ◫ Entertainment" (17 columns), inside
	// border+padding (6). minDashboardWidth moves with it, so the main
	// pane's own minimum width stays where the tables were tuned for.
	sidebarOuterWidth = 23
	logOuterHeight    = 9
	headerOuterHeight = 10
)

// logRows is how many entries the activity strip shows: its outer
// height less border+padding (4) and the title line and blank line (2).
const logRows = logOuterHeight - 6

type focusTarget int

const (
	focusSidebar focusTarget = iota
	focusMain
	focusLog // the activity strip, for scrolling back through it
	focusCount
)

// dashboard is huetui's main screen: a sidebar (Bridge plus each
// resource category), a main content pane driven by the navigation stack
// from last session (stack[0] is always *categoryPage; anything pushed
// on top renders inside this same pane, not full-screen), and a log pane
// fed by both local actions and the bridge's own live eventstream (see
// huesdk.Client.Events) -- Phase A's 5-second polling loop stood in for
// this until Phase B wired up the real thing.
type dashboard struct {
	client *huesdk.Client
	addr   string
	snap   snapshot

	sidebar sidebar
	stack   []page
	log     logPane
	focus   focusTarget

	// ctx/cancel bound the eventstream subscription's lifetime, canceled
	// on quit; events/errs are the channels huesdk.Client.Events returns,
	// read one at a time by waitForBridgeEvent (see Init).
	ctx    context.Context
	cancel context.CancelFunc
	events <-chan huesdk.Event
	errs   <-chan error

	width, height      int
	mainContentRows    int // see padToRows and the mainBox comment in View
	sidebarContentRows int // keeps sidebarBox's own border closing at the
	// same row as mainBox's, rather than relying on lipgloss.JoinHorizontal,
	// which only pads a shorter block with blank space -- it does not
	// extend that block's own border down to match (verified directly;
	// see the comment on sidebarBox in View for what that looked like).
}

func newDashboard(client *huesdk.Client, addr string, snap snapshot, width, height int) *dashboard {
	ctx, cancel := context.WithCancel(context.Background())
	d := &dashboard{
		client:  client,
		addr:    addr,
		snap:    snap,
		sidebar: newSidebar(),
		stack:   []page{newCategoryPage(client, snap, width, height)},
		log:     newLogPane(),
		ctx:     ctx,
		cancel:  cancel,
	}
	d.Resize(width, height)
	return d
}

// Init subscribes to the bridge's live eventstream. Called once, when
// Model first creates the dashboard.
func (d *dashboard) Init() tea.Cmd {
	d.events, d.errs = d.client.Events(d.ctx)
	return waitForBridgeEvent(d.events, d.errs)
}

func (d *dashboard) Resize(width, height int) {
	d.width, d.height = width, height
	if !d.fits() {
		return
	}

	// -2: mainContent() prepends its own section-title line + a blank
	// line above whatever the top page renders, on top of frame()'s own
	// header -- the page's internal height budget needs to shrink to
	// match, the same lesson as last session's frame()-width bug.
	mainHeight := height - headerOuterHeight - logOuterHeight - 2
	// -6: frame()'s own border(2)+padding(2)+header-line+blank(2), the
	// content budget left inside mainBox once frame() wraps it.
	d.mainContentRows = mainHeight - 6
	// -4: plainBox has no header line, just border(2)+padding(2) -- so
	// for sidebarBox's *outer* height to come out equal to mainBox's
	// (mainHeight), its content needs to be 2 rows taller than
	// mainContentRows to make up for the header line it doesn't have.
	d.sidebarContentRows = mainHeight - 4

	d.sidebar.Resize(sidebarOuterWidth)
	d.log.Resize(width, logOuterHeight)

	for _, p := range d.stack {
		_, _ = p.Update(d.pageSize())
	}
}

// pageSize is the size every page on the stack is told it has: the main
// pane's, less mainContent's own title lines (see Resize).
func (d *dashboard) pageSize() tea.WindowSizeMsg {
	return tea.WindowSizeMsg{
		Width:  d.width - sidebarOuterWidth,
		Height: d.height - headerOuterHeight - logOuterHeight - 2,
	}
}

func (d *dashboard) fits() bool {
	return d.width >= minDashboardWidth && d.height >= minDashboardHeight
}

func (d *dashboard) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		d.Resize(msg.Width, msg.Height)
		return nil

	case eventMsg:
		d.log.appendAll(logEntriesForEvent(d.client, d.snap, msg.event))
		d.applyEvent(msg.event)
		d.resyncStack()
		return waitForBridgeEvent(d.events, d.errs)

	case eventStreamErrMsg:
		d.log.appendf("external", "lost connection to bridge, reconnecting: %s", msg.err)
		return waitForBridgeEvent(d.events, d.errs)

	case snapshotLoadedMsg:
		// A manual "r" refresh -- see handleKey. The live eventstream
		// (eventMsg above) is the normal source of external-change log
		// entries now, so a full resync doesn't try to diff and re-log
		// anything; it just resyncs d.snap and every page's own view of it.
		d.snap = msg.snap
		for _, p := range d.stack {
			_, _ = p.Update(msg)
		}
		return nil

	case snapshotErrMsg:
		for _, p := range d.stack {
			_, _ = p.Update(msg)
		}
		return nil

	case lightToggledMsg:
		d.logLightToggled(msg)
		return d.updateTop(msg)

	case groupToggledMsg:
		d.logGroupToggled(msg)
		return d.updateTop(msg)

	case sceneRecalledMsg:
		d.logSceneRecalled(msg)
		return d.updateTop(msg)

	case lightUpdatedMsg:
		d.logLightUpdated(msg)
		return d.updateTop(msg)

	case groupCreatedMsg:
		d.logGroupCreated(msg)
		return d.refreshAfterCreate(msg.err, d.updateTop(msg))

	case sceneUpdatedMsg:
		d.logSceneUpdated(msg)
		applySceneUpdate(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case sceneCreatedMsg:
		d.logSceneCreated(msg)
		return d.refreshAfterCreate(msg.err, d.updateTop(msg))

	case systemSavedMsg:
		d.logSystemSaved(msg)
		if msg.id == "" {
			return d.refreshAfterCreate(msg.err, d.updateTop(msg))
		}
		applySystemSaved(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case motionAreaSavedMsg:
		d.logMotionAreaSaved(msg)
		if msg.id == "" {
			return d.refreshAfterCreate(msg.err, d.updateTop(msg))
		}
		applyMotionAreaSaved(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case entertainmentSavedMsg:
		d.logEntertainmentSaved(msg)
		if msg.id == "" {
			return d.refreshAfterCreate(msg.err, d.updateTop(msg))
		}
		applyEntertainmentSaved(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case automationSavedMsg:
		d.logAutomationSaved(msg)
		if msg.id == "" {
			return d.refreshAfterCreate(msg.err, d.updateTop(msg))
		}
		applyAutomationSaved(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case smartSceneSavedMsg:
		d.logSmartSceneSaved(msg)
		if msg.id == "" {
			return d.refreshAfterCreate(msg.err, d.updateTop(msg))
		}
		applySmartSceneSaved(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case automationUpdatedMsg:
		d.logAutomationUpdated(msg)
		applyAutomationUpdate(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case deviceUpdatedMsg:
		d.logDeviceUpdated(msg)
		applyDeviceUpdate(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case deviceIdentifiedMsg:
		d.logDeviceIdentified(msg)
		return d.updateTop(msg)

	case resourceDeletedMsg:
		d.logResourceDeleted(msg)
		removeDeleted(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case sensorUpdatedMsg:
		d.logSensorUpdated(msg)
		applySensorUpdate(&d.snap, msg)
		d.resyncStack()
		return d.updateTop(msg)

	case pushMsg:
		// A new page only hears about the window size on the next
		// resize, so tell it now -- pages that scroll need it.
		_, _ = msg.page.Update(d.pageSize())
		d.stack = append(d.stack, msg.page)
		return msg.then

	case popMsg:
		if len(d.stack) > 1 {
			d.stack = d.stack[:len(d.stack)-1]
		}
		return nil

	case tea.KeyPressMsg:
		return d.handleKey(msg)

	case tea.PasteMsg:
		if p, ok := d.stack[len(d.stack)-1].(typingPage); ok {
			if input := p.activeInput(); input != nil {
				var cmd tea.Cmd
				*input, cmd = input.Update(msg)
				return cmd
			}
		}
	}

	return d.updateTop(msg)
}

// resyncStack hands every page on the stack the dashboard's current
// d.snap, after something (an event, a local mutation) changed it.
func (d *dashboard) resyncStack() {
	for _, p := range d.stack {
		_, _ = p.Update(snapshotLoadedMsg{snap: d.snap})
	}
}

func (d *dashboard) updateTop(msg tea.Msg) tea.Cmd {
	if len(d.stack) == 0 {
		return nil
	}
	top := d.stack[len(d.stack)-1]
	newTop, cmd := top.Update(msg)
	d.stack[len(d.stack)-1] = newTop
	return cmd
}

func (d *dashboard) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	// A pushed page owns the keyboard, whichever pane had focus when it
	// was pushed (the Bridge row's "i" pushes from the sidebar) -- and
	// that includes the global keys: the page may be typing into a text
	// field (a name with an "r" or "q" in it) or use the key itself
	// (e.g. "r" to rename).
	if len(d.stack) > 1 {
		return d.updateTop(msg)
	}
	switch msg.String() {
	case "r":
		return fetchSnapshotCmd(d.client)
	case "q":
		d.cancel()
		return tea.Quit
	}

	// tab/shift+tab cycle focus through the three panes.
	switch msg.String() {
	case "tab":
		d.focus = (d.focus + 1) % focusCount
		return nil
	case "shift+tab":
		d.focus = (d.focus + focusCount - 1) % focusCount
		return nil
	}

	if d.focus == focusLog {
		switch msg.String() {
		case "esc":
			d.focus = focusMain
		case "enter":
			return push(&activityPage{log: &d.log, offset: d.log.offset})
		default:
			handleScrollKey(msg.String(), &d.log.offset, len(d.log.entries), logRows)
		}
		return nil
	}

	if d.focus == focusSidebar {
		switch msg.String() {
		case "enter", "right", "l":
			// Always just moves focus into the main pane, regardless of
			// which row is selected -- for Bridge, that pane is the
			// overview card (see bridgeOverview), not the info view;
			// "i" below is the only thing that opens info.
			d.focus = focusMain
			return nil
		case "i":
			if d.sidebar.Selected() == sidebarBridge {
				return openBridgeInfo(d.client, d.addr, d.snap)
			}
			return nil
		default:
			d.sidebar.handleKey(msg)
			d.syncCategoryFromSidebar()
			return nil
		}
	}

	// focus == focusMain, on the category page itself
	switch msg.String() {
	case "esc", "left", "h":
		d.focus = focusSidebar
		return nil
	}
	// The Bridge row has no table of its own -- its "page" is just the
	// overview card in mainContent() -- so only "i" (bridge info) does
	// anything here; falling through to updateTop() for any other key
	// would hand it to categoryPage, whose openDetail/openInfo/
	// quickAction act on whatever resource tab was last active (e.g.
	// Rooms), not the bridge.
	if d.sidebar.Selected() == sidebarBridge {
		if msg.String() == "i" {
			return openBridgeInfo(d.client, d.addr, d.snap)
		}
		return nil
	}
	return d.updateTop(msg)
}

// syncCategoryFromSidebar updates the bottom of the stack's active
// resource whenever the sidebar's own cursor moves -- live preview, no
// separate "confirm" step. This is the one place dashboard reaches into
// stack[0] by concrete type rather than through the page interface,
// since this is mutating the bottom page in place, not navigating.
func (d *dashboard) syncCategoryFromSidebar() {
	item := d.sidebar.Selected()
	if item == sidebarBridge {
		return
	}
	if cat, ok := d.stack[0].(*categoryPage); ok {
		cat.active = item.toTabKind()
	}
}

// -- local-action logging --
//
// Each case below both logs a "you ..." entry (resolving names from the
// snapshot) and forwards the same message to the stack's top page,
// exactly as these messages were already handled before the dashboard
// existed -- logging is additive, never a replacement.

func (d *dashboard) logLightToggled(msg lightToggledMsg) {
	name := d.lightName(msg.id)
	switch {
	case msg.err != nil:
		d.log.appendf("you", "toggle %s failed: %s", name, msg.err)
	case msg.unconfirmed:
		d.log.appendf("you", "turned %s %s, but it didn't confirm -- it may be unreachable", name, onOff(msg.on))
	default:
		d.log.appendf("you", "turned %s %s", name, onOff(msg.on))
	}
}

func (d *dashboard) logGroupToggled(msg groupToggledMsg) {
	name := d.groupName(msg.id)
	switch {
	case msg.err != nil:
		d.log.appendf("you", "toggle %s failed: %s", name, msg.err)
	case msg.unconfirmed:
		d.log.appendf("you", "turned %s %s, but a light in it didn't confirm -- it may be unreachable", name, onOff(msg.on))
	default:
		d.log.appendf("you", "turned %s %s", name, onOff(msg.on))
	}
}

func (d *dashboard) logSceneRecalled(msg sceneRecalledMsg) {
	name := d.sceneName(msg.id)
	switch {
	case msg.err != nil:
		d.log.appendf("you", "recall %s failed: %s", name, msg.err)
	case msg.unconfirmed:
		d.log.appendf("you", "recalled scene %s, but a light in it didn't confirm -- it may be unreachable", name)
	default:
		d.log.appendf("you", "recalled scene %s", name)
	}
}

func (d *dashboard) logLightUpdated(msg lightUpdatedMsg) {
	name := d.lightName(msg.id)
	switch {
	case msg.err != nil:
		d.log.appendf("you", "update %s failed: %s", name, msg.err)
	case msg.unconfirmed:
		d.log.appendf("you", "updated %s, but it didn't confirm -- it may be unreachable", name)
	default:
		d.log.appendf("you", "updated %s", name)
	}
}

func (d *dashboard) logGroupCreated(msg groupCreatedMsg) {
	if msg.err != nil {
		d.log.appendf("you", "create %s %s failed: %s", msg.kind.singular(), msg.name, msg.err)
		return
	}
	d.log.appendf("you", "created %s %s", msg.kind.singular(), msg.name)
}

// refreshAfterCreate follows a successful create with a snapshot
// refetch: a create response is only a ResourceRef, so there's nothing
// to merge into d.snap locally the way deletes and updates do.
func (d *dashboard) refreshAfterCreate(err error, cmd tea.Cmd) tea.Cmd {
	if err != nil {
		return cmd
	}
	return tea.Batch(cmd, fetchSnapshotCmd(d.client))
}

func (d *dashboard) logSceneUpdated(msg sceneUpdatedMsg) {
	name := d.sceneName(msg.id)
	switch {
	case msg.err != nil:
		d.log.appendf("you", "update scene %s failed: %s", name, msg.err)
	case msg.name != "":
		d.log.appendf("you", "renamed scene %s to %s", name, msg.name)
	default:
		d.log.appendf("you", "saved current light states to scene %s", name)
	}
}

func (d *dashboard) logSceneCreated(msg sceneCreatedMsg) {
	if msg.err != nil {
		d.log.appendf("you", "create scene %s failed: %s", msg.name, msg.err)
		return
	}
	d.log.appendf("you", "created scene %s", msg.name)
}

func (d *dashboard) logSystemSaved(msg systemSavedMsg) {
	name := msg.name
	for _, r := range buildSystemRows(d.snap) {
		if msg.id != "" && r.id == msg.id {
			name = r.name
		}
	}
	kind := strings.ToLower(msg.kind.label())
	switch {
	case msg.err != nil:
		d.log.appendf("you", "save %s %s failed: %s", kind, name, msg.err)
	case msg.kind == sysGeolocation:
		d.log.appendf("you", "set the bridge's location")
	case msg.id == "":
		d.log.appendf("you", "created %s %s", kind, name)
	case msg.atHome != nil && *msg.atHome:
		d.log.appendf("you", "marked %s at home", name)
	case msg.atHome != nil:
		d.log.appendf("you", "marked %s away", name)
	case msg.name != "" && msg.name != name:
		d.log.appendf("you", "renamed %s %s to %s", kind, name, msg.name)
	default:
		d.log.appendf("you", "updated %s %s", kind, name)
	}
}

func (d *dashboard) logMotionAreaSaved(msg motionAreaSavedMsg) {
	name := msg.name
	for _, a := range d.snap.motionAreas {
		if msg.id != "" && a.ID == msg.id {
			name = a.Name
		}
	}
	u := msg.update
	switch {
	case msg.err != nil:
		d.log.appendf("you", "save motion area %s failed: %s", name, msg.err)
	case msg.id == "":
		d.log.appendf("you", "created motion area %s", name)
	case u.Name != nil:
		d.log.appendf("you", "renamed motion area %s to %s", name, *u.Name)
	case u.Enabled != nil && *u.Enabled:
		d.log.appendf("you", "enabled motion area %s", name)
	case u.Enabled != nil:
		d.log.appendf("you", "disabled motion area %s", name)
	case u.Group != nil:
		d.log.appendf("you", "moved motion area %s to %s", name, ownerNames(d.snap)(*u.Group))
	default:
		d.log.appendf("you", "updated the cameras in motion area %s", name)
	}
}

func (d *dashboard) logEntertainmentSaved(msg entertainmentSavedMsg) {
	name := msg.name
	for _, c := range d.snap.entertainmentConfigs {
		if c.ID == msg.id && msg.id != "" {
			name = c.Metadata.Name
		}
	}
	switch {
	case msg.err != nil:
		d.log.appendf("you", "save entertainment area %s failed: %s", name, msg.err)
	case msg.id == "":
		d.log.appendf("you", "created entertainment area %s", name)
	case msg.name != "":
		d.log.appendf("you", "renamed entertainment area %s to %s", name, msg.name)
	case msg.ctype != "":
		d.log.appendf("you", "set entertainment area %s to %s", name, msg.ctype)
	default:
		d.log.appendf("you", "updated the lights in entertainment area %s", name)
	}
}

func (d *dashboard) logAutomationSaved(msg automationSavedMsg) {
	switch {
	case msg.err != nil:
		d.log.appendf("you", "save automation %s failed: %s", msg.name, msg.err)
	case msg.id == "":
		d.log.appendf("you", "created automation %s", msg.name)
	default:
		d.log.appendf("you", "updated the configuration of automation %s", msg.name)
	}
}

func (d *dashboard) logSmartSceneSaved(msg smartSceneSavedMsg) {
	switch {
	case msg.err != nil:
		d.log.appendf("you", "save smart scene %s failed: %s", msg.name, msg.err)
	case msg.id == "":
		d.log.appendf("you", "created smart scene %s", msg.name)
	default:
		d.log.appendf("you", "updated the schedule of smart scene %s", msg.name)
	}
}

func (d *dashboard) logAutomationUpdated(msg automationUpdatedMsg) {
	name := msg.id
	for _, r := range buildAutomationRows(d.snap) {
		if r.id == msg.id {
			name = r.name
		}
	}
	kind := strings.ToLower(msg.kind.label())
	switch {
	case msg.err != nil:
		d.log.appendf("you", "change %s %s failed: %s", kind, name, msg.err)
	case msg.name != "":
		d.log.appendf("you", "renamed %s %s to %s", kind, name, msg.name)
	case msg.kind == automationSmartScene && *msg.on:
		d.log.appendf("you", "started smart scene %s", name)
	case msg.kind == automationSmartScene:
		d.log.appendf("you", "stopped smart scene %s", name)
	case *msg.on:
		d.log.appendf("you", "enabled automation %s", name)
	default:
		d.log.appendf("you", "disabled automation %s", name)
	}
}

func (d *dashboard) logDeviceUpdated(msg deviceUpdatedMsg) {
	name := d.deviceName(msg.deviceID)
	if msg.err != nil {
		d.log.appendf("you", "change %s %s failed: %s", name, msg.field, msg.err)
		return
	}
	switch msg.field {
	case fieldName:
		d.log.appendf("you", "renamed device %s to %s", name, msg.value)
	case fieldMute:
		d.log.appendf("you", "set %s to %s", name, msg.value)
	case fieldChime, fieldAlarm:
		d.log.appendf("you", "played %s %s on %s", msg.field, humanize(msg.value), name)
	default:
		d.log.appendf("you", "set %s %s to %s", name, msg.field, humanize(msg.value))
	}
}

func (d *dashboard) deviceName(id string) string {
	for _, dev := range d.snap.devices {
		if dev.ID == id {
			return dev.Metadata.Name
		}
	}
	return id
}

func (d *dashboard) logDeviceIdentified(msg deviceIdentifiedMsg) {
	name := d.deviceName(msg.id)
	if msg.err != nil {
		d.log.appendf("you", "identify %s failed: %s", name, msg.err)
		return
	}
	d.log.appendf("you", "identified %s", name)
}

func (d *dashboard) logResourceDeleted(msg resourceDeletedMsg) {
	if msg.err != nil {
		d.log.appendf("you", "delete %s %s failed: %s", msg.kind, msg.name, msg.err)
		return
	}
	d.log.appendf("you", "deleted %s %s", msg.kind, msg.name)
}

func (d *dashboard) logSensorUpdated(msg sensorUpdatedMsg) {
	name := d.sensorName(msg.id)
	if msg.err != nil {
		d.log.appendf("you", "update %s failed: %s", name, msg.err)
		return
	}
	switch {
	case msg.enabled != nil && *msg.enabled:
		d.log.appendf("you", "enabled %s", name)
	case msg.enabled != nil:
		d.log.appendf("you", "disabled %s", name)
	case msg.sensitivity != nil:
		d.log.appendf("you", "set %s sensitivity to %d", name, *msg.sensitivity)
	}
}

func (d *dashboard) sensorName(id string) string {
	for _, r := range append(buildSensorRows(d.snap), buildAreaMotionRows(d.snap)...) {
		if r.id == id {
			return r.name + " (" + strings.ToLower(r.kind.label()) + ")"
		}
	}
	return id
}

func (d *dashboard) lightName(id string) string {
	return lightNameInSnapshot(d.snap, id)
}

// groupName resolves a grouped_light's own ID (not the room/zone ID) to
// the room or zone it belongs to, via GroupedLight.Owner.
func (d *dashboard) groupName(groupedLightID string) string {
	for _, gl := range d.snap.groupedLights {
		if gl.ID != groupedLightID {
			continue
		}
		for _, r := range d.snap.rooms {
			if r.ID == gl.Owner.RID {
				return r.Metadata.Name
			}
		}
		for _, z := range d.snap.zones {
			if z.ID == gl.Owner.RID {
				return z.Metadata.Name
			}
		}
	}
	return groupedLightID
}

func (d *dashboard) sceneName(id string) string {
	for _, s := range d.snap.scenes {
		if s.ID == id {
			return s.Metadata.Name
		}
	}
	return id
}

// -- view --

func (d *dashboard) View() string {
	if !d.fits() {
		return fmt.Sprintf("\nterminal too small -- need at least %dx%d, currently %dx%d\n",
			minDashboardWidth, minDashboardHeight, d.width, d.height)
	}

	header := d.renderHeader()

	// Both boxes' *content* is padded to a row count chosen so their
	// outer rendered heights come out equal (mainHeight). This matters:
	// lipgloss.JoinHorizontal only pads a shorter block with blank
	// space, it does not extend that block's own border down to match --
	// so without this, sidebarBox's border closes early and the rest of
	// the row is just a blank gap, not a sidebar that "reaches" the log
	// pane. Pre-equalizing the heights here means JoinHorizontal has
	// nothing to pad and both borders close on the same line.
	sidebarBox := plainBoxColored(sidebarOuterWidth, hueBlue, padToRows(d.sidebar.View(d.focus == focusSidebar), d.sidebarContentRows))
	mainContent := truncateLines(d.mainContent(), d.width-sidebarOuterWidth-frameOverhead)
	mainBox := frameColored(d.width-sidebarOuterWidth, huePink, d.addr, padToRows(keepLastLine(mainContent, d.mainContentRows), d.mainContentRows))
	topRow := lipgloss.JoinHorizontal(lipgloss.Top, sidebarBox, mainBox)

	// -6 here mirrors frame()'s own header+blank-line cost (border+padding
	// is 4, +2 for this manually-rendered title) so this box's content
	// budget matches what frame() would have given it.
	logColor := hueGreen
	if d.focus == focusLog {
		logColor = hueAmber
	}
	logHeader := ansi.Truncate(d.log.header(d.focus == focusLog, logRows), d.width-6, "…")
	logBox := plainBoxColored(d.width, logColor, logHeader+"\n\n"+d.log.View(logRows))

	return lipgloss.JoinVertical(lipgloss.Left, header, topRow, logBox)
}

// renderHeader is the dashboard's greeting banner: "PHILIPS" over the
// "hue" wordmark (echoing the real brand's company-over-product
// layout), centered, full width, swept across the color spectrum since
// that's the whole point of the product. Built directly rather than
// through frame() -- frame()'s own "● huetui" line would be redundant
// sitting right above a logo that already says "hue".
func (d *dashboard) renderHeader() string {
	style := appBorderStyle.Align(lipgloss.Center)
	if inner := d.width - 6; inner > 20 {
		style = style.Width(d.width)
	}
	content := lipgloss.JoinVertical(lipgloss.Center, subtitleStyle.Render(hueLogoPhilips), renderSpectrumArt(hueLogoArt))
	return style.Render(content)
}

// padToRows pads content with trailing blank lines so it's exactly
// rows tall (or truncates if, unexpectedly, it's taller) -- the same
// technique logPane.View uses, deliberately avoiding lipgloss's
// Height() on a bordered+padded style, which doesn't just add blank
// rows the way Width() doesn't just add columns (see frame()'s own
// comment) -- forcing the box to a size by padding its content first
// is the one way this project has found to reliably control a
// bordered box's rendered dimensions.
// truncateLines cuts every line of content to at most width columns.
// The main pane's frame wraps anything wider, and a wrapped line makes
// the pane a row taller than the sidebar beside it, breaking the layout
// -- so a too-long line (a page's help line on a narrow terminal, say)
// loses its end instead.
func truncateLines(content string, width int) string {
	lines := strings.Split(content, "\n")
	for i, l := range lines {
		if ansi.StringWidth(l) > width {
			lines[i] = ansi.Truncate(l, width, "…")
		}
	}
	return strings.Join(lines, "\n")
}

// keepLastLine fits content into rows lines by dropping lines just
// above its last one, rather than the last one itself. Every page ends
// with its help line, so on a terminal too short for the whole page
// this loses some body instead of the line that says which keys work.
func keepLastLine(content string, rows int) string {
	lines := strings.Split(content, "\n")
	if rows < 2 || len(lines) <= rows {
		return content
	}
	return strings.Join(append(lines[:rows-1], lines[len(lines)-1]), "\n")
}

func padToRows(content string, rows int) string {
	lines := strings.Split(content, "\n")
	for len(lines) < rows {
		lines = append(lines, "")
	}
	if len(lines) > rows {
		lines = lines[:rows]
	}
	return strings.Join(lines, "\n")
}

func (d *dashboard) mainContent() string {
	top := d.stack[len(d.stack)-1]
	if len(d.stack) == 1 && d.sidebar.Selected() == sidebarBridge {
		return d.bridgeOverview()
	}
	title := top.Title()
	if title == "" {
		return top.View()
	}
	return titleStyle.Render(title) + "\n\n" + top.View()
}

// bridgeOverview is what the main pane shows while the Bridge row is
// selected: a general summary of every other category (not just raw
// counts, but how many of each are actually on/active right now), since
// the bridge's own hardware/firmware detail lives one level down, behind
// "i" (see openBridgeInfo).
func (d *dashboard) bridgeOverview() string {
	lightsOn := 0
	for _, l := range d.snap.lights {
		if l.On.On {
			lightsOn++
		}
	}
	roomsOn := groupsOnCount(d.snap.rooms, func(r huesdk.Room) string { return r.ID }, d.snap.groupedLights)
	zonesOn := groupsOnCount(d.snap.zones, func(z huesdk.Zone) string { return z.ID }, d.snap.groupedLights)
	scenesActive := 0
	for _, s := range d.snap.scenes {
		if s.Status != nil && s.Status.Active != "" && s.Status.Active != "inactive" {
			scenesActive++
		}
	}

	automationsOn := 0
	for _, r := range buildAutomationRows(d.snap) {
		if r.on {
			automationsOn++
		}
	}

	row := func(label string, total, active int, activeLabel string) string {
		return fmt.Sprintf("%-14s%-5d(%d %s)", label, total, active, activeLabel)
	}
	count := func(label string, total int) string {
		return fmt.Sprintf("%-14s%d", label, total)
	}
	// Two columns, so the card still fits the main pane at the minimum
	// terminal height.
	left := []string{
		row("Rooms", len(d.snap.rooms), roomsOn, "on"),
		row("Zones", len(d.snap.zones), zonesOn, "on"),
		row("Lights", len(d.snap.lights), lightsOn, "on"),
		row("Scenes", len(d.snap.scenes), scenesActive, "active"),
	}
	right := []string{
		count("Devices", len(d.snap.devices)),
		count("Sensors", len(buildSensorRows(d.snap))),
		row("Automations", len(d.snap.behaviorInstances)+len(d.snap.smartScenes), automationsOn, "on"),
		count("Entertainment", len(d.snap.entertainmentConfigs)),
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("Bridge") + "\n\n")
	for i := range left {
		fmt.Fprintf(&b, "%-32s%s\n", left[i], right[i])
	}
	b.WriteString("\n" + helpStyle.Render("i  bridge info"))
	return b.String()
}

// groupsOnCount counts how many of items have a grouped_light reporting
// On -- shared by rooms and zones, which are distinct huesdk types but
// both get their aggregate on/off state via a grouped_light keyed by id.
func groupsOnCount[T any](items []T, id func(T) string, groupedLights []huesdk.GroupedLight) int {
	n := 0
	for _, it := range items {
		if gl, found := groupedLightFor(groupedLights, id(it)); found && gl.On != nil && gl.On.On {
			n++
		}
	}
	return n
}

// -- live eventstream --

// eventMsg/eventStreamErrMsg carry one message at a time off the
// channels huesdk.Client.Events returns; waitForBridgeEvent re-issues
// itself from both message handlers in Update, the same
// self-rescheduling tea.Cmd idiom Phase A's scheduleNextPoll used for its
// timer, just reading a channel instead of sleeping.
type eventMsg struct{ event huesdk.Event }

type eventStreamErrMsg struct{ err error }

func waitForBridgeEvent(events <-chan huesdk.Event, errs <-chan error) tea.Cmd {
	return func() tea.Msg {
		select {
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			return eventMsg{event: ev}
		case err, ok := <-errs:
			if !ok {
				return nil
			}
			return eventStreamErrMsg{err: err}
		}
	}
}

// applyEvent merges one eventstream Event's resource deltas into d.snap
// in place. Each merge gives the changed field(s) a fresh pointer rather
// than mutating the existing pointee (see mergeLightEvent/
// mergeGroupedLightEvent) so a Light/GroupedLight value copied elsewhere
// before this event arrived (e.g. a pushed lightDetailPage's own light
// field) is never silently changed out from under it through a shared
// pointer -- only snapshotLoadedMsg forwarding, which every page already
// handles explicitly, is how a change actually propagates.
func (d *dashboard) applyEvent(ev huesdk.Event) {
	for _, res := range ev.Data {
		switch res.RType {
		case "light":
			var delta huesdk.LightEvent
			if err := res.Decode(&delta); err != nil {
				continue
			}
			for i := range d.snap.lights {
				if d.snap.lights[i].ID == res.ID {
					mergeLightEvent(&d.snap.lights[i], delta)
					break
				}
			}
		case "grouped_light":
			var delta huesdk.GroupedLightEvent
			if err := res.Decode(&delta); err != nil {
				continue
			}
			for i := range d.snap.groupedLights {
				if d.snap.groupedLights[i].ID == res.ID {
					mergeGroupedLightEvent(&d.snap.groupedLights[i], delta)
					break
				}
			}
		case "behavior_instance", "smart_scene":
			mergeAutomationEvent(&d.snap, res)
		case "entertainment_configuration":
			mergeEntertainmentEvent(&d.snap, res)
		case "motion_area_configuration":
			mergeMotionAreaEvent(&d.snap, res)
		case "zigbee_connectivity":
			mergeZigbeeEvent(&d.snap, res)
		default:
			mergeSensorEvent(&d.snap, res)
		}
	}
}

func mergeLightEvent(l *huesdk.Light, delta huesdk.LightEvent) {
	if delta.On != nil {
		l.On = *delta.On
	}
	if delta.Dimming != nil && l.Dimming != nil {
		l.Dimming = &huesdk.Dimming{Brightness: delta.Dimming.Brightness}
	}
	if delta.Color != nil && l.Color != nil {
		c := *l.Color
		c.XY = delta.Color.XY
		l.Color = &c
	}
	if delta.ColorTemperature != nil && l.ColorTemperature != nil {
		ct := *l.ColorTemperature
		ct.Mirek = delta.ColorTemperature.Mirek
		ct.MirekValid = delta.ColorTemperature.MirekValid
		l.ColorTemperature = &ct
	}
}

func mergeGroupedLightEvent(gl *huesdk.GroupedLight, delta huesdk.GroupedLightEvent) {
	if delta.On != nil {
		gl.On = &huesdk.OnState{On: delta.On.On}
	}
	if delta.Dimming != nil {
		gl.Dimming = &huesdk.Dimming{Brightness: delta.Dimming.Brightness}
	}
}
