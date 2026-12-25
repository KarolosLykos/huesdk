package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/karoloslykos/huesdk"
)

// automationSavedMsg reports an automation create (id == "") or a
// configuration edit.
type automationSavedMsg struct {
	id     string
	name   string
	config json.RawMessage
	err    error
}

func createAutomationCmd(client *huesdk.Client, scriptID, name string, config json.RawMessage) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateBehaviorInstance(context.Background(), huesdk.BehaviorInstanceCreate{
			ScriptID:      scriptID,
			Enabled:       true,
			Configuration: config,
			Metadata:      &huesdk.BehaviorInstanceMetadata{Name: name},
		})
		return automationSavedMsg{name: name, config: config, err: err}
	}
}

func updateAutomationConfigCmd(client *huesdk.Client, id, name string, config json.RawMessage) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateBehaviorInstance(context.Background(), id, huesdk.BehaviorInstanceUpdate{Configuration: config})
		return automationSavedMsg{id: id, name: name, config: config, err: err}
	}
}

func applyAutomationSaved(snap *snapshot, msg automationSavedMsg) {
	if msg.err != nil || msg.id == "" {
		return
	}
	snap.behaviorInstances = replaced(snap.behaviorInstances, func(b huesdk.BehaviorInstance) bool { return b.ID == msg.id },
		func(b huesdk.BehaviorInstance) huesdk.BehaviorInstance { b.Configuration = msg.config; return b })
}

// prettyJSON indents raw JSON for editing or reading, or returns it
// untouched if it isn't valid.
func prettyJSON(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var buf bytes.Buffer
	if json.Indent(&buf, raw, "", "  ") != nil {
		return string(raw)
	}
	return buf.String()
}

// -- scripts an automation can run --

// automationScript is a behavior_script or behavior_script_formula --
// the bridge-side programs an automation is a configured instance of.
type automationScript struct {
	id          string
	name        string
	category    string
	description string
	schema      json.RawMessage
	max         *int
	used        int
}

func (s automationScript) full() bool { return s.max != nil && s.used >= *s.max }

func automationScripts(snap snapshot) []automationScript {
	used := map[string]int{}
	for _, b := range snap.behaviorInstances {
		used[b.ScriptID]++
	}
	var out []automationScript
	for _, s := range snap.behaviorScripts {
		out = append(out, automationScript{s.ID, s.Metadata.Name, s.Metadata.Category, s.Description, s.ConfigurationSchema, s.MaxNumberInstances, used[s.ID]})
	}
	for _, f := range snap.behaviorFormulas {
		out = append(out, automationScript{f.ID, f.Metadata.Name, f.Metadata.Category, f.Description, f.ConfigurationSchema, f.MaxNumberInstances, used[f.ID]})
	}
	return out
}

func findScript(snap snapshot, id string) (automationScript, bool) {
	for _, s := range automationScripts(snap) {
		if s.id == id {
			return s, true
		}
	}
	return automationScript{}, false
}

// -- configuration editor --

// configEditorPage edits an automation's configuration as raw JSON. The
// configuration's shape is defined per script by a JSON schema, which
// tab shows for reference; a typed form would mean a JSON-schema form
// generator, which is out of scope. Used for both create (scriptID set,
// id empty) and edit.
type configEditorPage struct {
	client   *huesdk.Client
	id       string
	scriptID string
	name     string
	script   string
	schema   string

	editor     textarea.Model
	showSchema bool
	schemaTop  int
	height     int

	saving  bool
	message string
}

func newConfigEditorPage(client *huesdk.Client, id, scriptID, name, scriptName string, schema, config json.RawMessage) *configEditorPage {
	ta := textarea.New()
	ta.SetStyles(textarea.DefaultStyles(hasDarkBackground))
	ta.ShowLineNumbers = false
	ta.MaxHeight = 0
	ta.CharLimit = 0
	ta.Prompt = "│ "
	ta.SetValue(valueOr(prettyJSON(config), "{}"))
	ta.MoveToBegin() // SetValue leaves the cursor, and so the view, at the end
	ta.Focus()
	return &configEditorPage{
		client: client, id: id, scriptID: scriptID, name: name, script: scriptName,
		schema: valueOr(prettyJSON(schema), "(this script publishes no schema)"),
		editor: ta, height: 20,
	}
}

func (p *configEditorPage) Title() string {
	if p.id == "" {
		return "Automations › New automation"
	}
	return "Automations › " + p.name + " › Configuration"
}

// bodyRows is how many lines the editor (or the schema view) gets.
func (p *configEditorPage) bodyRows() int {
	rows := p.height - pageChromeRows - 4 // header (2), blank + help (2)
	if p.saving || p.message != "" {
		rows -= 2
	}
	return max(3, rows)
}

func (p *configEditorPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.height = msg.Height
		p.editor.SetWidth(max(20, msg.Width-frameOverhead-2))
		p.editor.SetHeight(p.bodyRows())
		return p, nil

	case automationSavedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("save failed: " + msg.err.Error())
			p.editor.SetHeight(p.bodyRows())
			return p, nil
		}
		return p, pop

	case tea.PasteMsg:
		if p.saving || p.showSchema {
			return p, nil
		}
		var cmd tea.Cmd
		p.editor, cmd = p.editor.Update(msg)
		return p, cmd

	case tea.KeyPressMsg:
		if p.saving {
			return p, nil
		}
		switch msg.String() {
		case "esc":
			return p, pop
		case "tab":
			p.showSchema = !p.showSchema
			return p, nil
		case "ctrl+s":
			return p, p.save()
		}
		if p.showSchema {
			switch msg.String() {
			case "up", "k":
				p.schemaTop = max(0, p.schemaTop-1)
			case "down", "j":
				p.schemaTop = min(p.schemaTop+1, max(0, strings.Count(p.schema, "\n")))
			}
			return p, nil
		}
		var cmd tea.Cmd
		p.editor, cmd = p.editor.Update(msg)
		return p, cmd
	}
	return p, nil
}

func (p *configEditorPage) save() tea.Cmd {
	raw := strings.TrimSpace(p.editor.Value())
	if !json.Valid([]byte(raw)) {
		p.message = errorStyle.Render("not valid JSON -- fix it before saving")
		p.editor.SetHeight(p.bodyRows())
		return nil
	}
	var buf bytes.Buffer
	_ = json.Compact(&buf, []byte(raw))
	config := json.RawMessage(buf.Bytes())

	p.saving, p.message = true, ""
	if p.id == "" {
		return createAutomationCmd(p.client, p.scriptID, p.name, config)
	}
	return updateAutomationConfigCmd(p.client, p.id, p.name, config)
}

func (p *configEditorPage) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · runs %s\n\n", p.name, p.script)

	if p.showSchema {
		lines := strings.Split(p.schema, "\n")
		start := min(p.schemaTop, len(lines)-1)
		end := min(len(lines), start+p.bodyRows())
		b.WriteString(lipgloss.NewStyle().Foreground(hueMuted).Render(strings.Join(lines[start:end], "\n")))
		b.WriteString("\n")
	} else {
		b.WriteString(p.editor.View() + "\n")
	}

	if p.saving {
		b.WriteString("\nsaving...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	help := "ctrl+s save · tab show schema · esc discard"
	if p.showSchema {
		help = "↑/↓ scroll · tab back to editing · ctrl+s save · esc discard"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

// openConfigEditor opens the editor on an existing automation.
func openConfigEditor(client *huesdk.Client, snap snapshot, id string) tea.Cmd {
	b, ok := findBehavior(snap, id)
	if !ok {
		return nil
	}
	script, _ := findScript(snap, b.ScriptID)
	name := valueOr(b.Metadata.Name, valueOr(script.name, "(unnamed)"))
	return push(newConfigEditorPage(client, b.ID, b.ScriptID, name, valueOr(script.name, b.ScriptID), script.schema, b.Configuration))
}

// -- create: pick a script, name it, then the editor --

// automationCreatePage collects a new automation's script and name,
// then hands over to configEditorPage, which does the actual create.
type automationCreatePage struct {
	client    *huesdk.Client
	scripts   []automationScript
	step      int // 0 = picking, 1 = naming
	cursor    int
	nameInput textinput.Model
	message   string
}

func newAutomationCreatePage(client *huesdk.Client, scripts []automationScript) *automationCreatePage {
	return &automationCreatePage{client: client, scripts: scripts, nameInput: newNameInput("Automation name", "")}
}

func (p *automationCreatePage) Title() string { return "Automations › New automation" }

func (p *automationCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}
	if p.step == 0 {
		p.message = ""
		switch key.String() {
		case "esc":
			return p, pop
		case "up", "k":
			if p.cursor > 0 {
				p.cursor--
			}
		case "down", "j":
			if p.cursor < len(p.scripts)-1 {
				p.cursor++
			}
		case "enter":
			if len(p.scripts) == 0 {
				return p, nil
			}
			if s := p.scripts[p.cursor]; s.full() {
				p.message = errorStyle.Render(fmt.Sprintf("%s already has its maximum of %d automations", s.name, *s.max))
				return p, nil
			}
			p.step = 1
			p.nameInput.SetValue(p.scripts[p.cursor].name)
			p.nameInput.CursorEnd()
			p.nameInput.Focus()
			return p, textinput.Blink
		}
		return p, nil
	}

	switch key.String() {
	case "esc":
		p.step = 0
		p.nameInput.Blur()
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.nameInput.Value())
		if name == "" {
			return p, nil
		}
		s := p.scripts[p.cursor]
		return p, tea.Sequence(pop, push(newConfigEditorPage(p.client, "", s.id, name, s.name, s.schema, nil)))
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(key)
	return p, cmd
}

func (p *automationCreatePage) activeInput() *textinput.Model {
	if p.step == 1 {
		return &p.nameInput
	}
	return nil
}

func (p *automationCreatePage) View() string {
	var b strings.Builder
	if p.step == 1 {
		fmt.Fprintf(&b, "Runs: %s\n\nName:  %s\n\n", p.scripts[p.cursor].name, p.nameInput.View())
		b.WriteString(helpStyle.Render("enter continue to configuration · esc back"))
		return b.String()
	}
	if len(p.scripts) == 0 {
		return "The bridge reports no scripts to build an automation from.\n\n" + helpStyle.Render("esc back")
	}

	b.WriteString("Script to run:\n\n")
	for i, s := range p.scripts {
		cursor := "  "
		if i == p.cursor {
			cursor = "▸ "
		}
		usage := fmt.Sprintf("%d in use", s.used)
		if s.max != nil {
			usage = fmt.Sprintf("%d/%d in use", s.used, *s.max)
		}
		fmt.Fprintf(&b, "%s%-24s %-14s %s\n", cursor, s.name, valueOr(s.category, ""), helpStyle.Render(usage))
	}
	if d := p.scripts[p.cursor].description; d != "" {
		fmt.Fprintf(&b, "\n%s\n", helpStyle.Render(d))
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	b.WriteString("\n" + helpStyle.Render("↑/↓ move · enter continue · esc cancel"))
	return b.String()
}

// -- "new what?" --

// choice is one option on a choicePage.
type choice struct {
	label string
	open  tea.Cmd
}

// choicePage asks which of a few things to do, replacing itself with
// the chosen option's page -- used where one "n" key can create more
// than one kind of thing.
type choicePage struct {
	title   string
	choices []choice
	cursor  int
}

func (p *choicePage) Title() string { return p.title }

func (p *choicePage) Update(msg tea.Msg) (page, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return p, pop
		case "up", "k":
			p.cursor = max(0, p.cursor-1)
		case "down", "j":
			p.cursor = min(len(p.choices)-1, p.cursor+1)
		case "enter":
			return p, tea.Sequence(pop, p.choices[p.cursor].open)
		}
	}
	return p, nil
}

func (p *choicePage) View() string {
	var b strings.Builder
	for i, c := range p.choices {
		cursor := "  "
		if i == p.cursor {
			cursor = "▸ "
		}
		b.WriteString(cursor + c.label + "\n")
	}
	b.WriteString("\n" + helpStyle.Render("↑/↓ move · enter choose · esc cancel"))
	return b.String()
}
