//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"strings"
	"syscall/js"
)

// KeyChord matches an exact keyboard key and modifier combination. Keys use
// the same values as KeyEvent.Key (letters are matched case-insensitively).
type KeyChord struct {
	Key                    string
	Ctrl, Shift, Alt, Meta bool
}

// CtrlKey constructs a Ctrl+key shortcut.
func CtrlKey(key string) KeyChord { return KeyChord{Key: key, Ctrl: true} }

// String returns an easily displayed keyboard shortcut label.
func (k KeyChord) String() string {
	if k.Key == "" {
		return ""
	}
	parts := []string{}
	if k.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if k.Alt {
		parts = append(parts, "Alt")
	}
	if k.Shift {
		parts = append(parts, "Shift")
	}
	if k.Meta {
		parts = append(parts, "Meta")
	}
	key := k.Key
	if key == KeySpace {
		key = "Space"
	}
	if len(key) == 1 {
		key = strings.ToUpper(key)
	}
	return strings.Join(append(parts, key), "+")
}

// ShortcutBinding owns one global keyboard shortcut. Close unregisters it.
type ShortcutBinding struct {
	chord                           KeyChord
	fn                              func()
	enabled, inText, repeat, closed bool
}

var shortcutBindings []*ShortcutBinding
var shortcutListener js.Func

func shortcutTextTarget(e js.Value) bool {
	for target := e.Get("target"); target.Truthy(); target = target.Get("parentElement") {
		if target.Get("isContentEditable").Truthy() {
			return true
		}
		tag := target.Get("tagName")
		if tag.Type() == js.TypeString {
			switch tag.String() {
			case "INPUT", "TEXTAREA", "SELECT":
				return true
			}
		}
		if ctx := target.Get("editContext"); ctx.Type() == js.TypeObject && !ctx.IsNull() {
			return true
		}
	}
	return false
}

// Shortcut registers a global keyboard shortcut. By default it ignores typing
// targets, composition, repeat keydown, and already handled events. The most
// recently registered eligible binding wins. Call Close for page-scoped bindings.
func Shortcut(chord KeyChord, fn func()) *ShortcutBinding {
	b := &ShortcutBinding{chord: chord, fn: fn, enabled: true}
	if len(shortcutBindings) == 0 {
		shortcutListener = js.FuncOf(func(_ js.Value, args []js.Value) any {
			e := args[0]
			if e.Get("defaultPrevented").Truthy() || e.Get("isComposing").Truthy() || e.Get("key").String() == "Process" {
				return nil
			}
			for i := len(shortcutBindings) - 1; i >= 0; i-- {
				b := shortcutBindings[i]
				k := b.chord
				if b.closed || !b.enabled || b.fn == nil || k.Key == "" || (!b.repeat && e.Get("repeat").Truthy()) || (!b.inText && shortcutTextTarget(e)) {
					continue
				}
				if strings.EqualFold(k.Key, e.Get("key").String()) && k.Ctrl == e.Get("ctrlKey").Bool() && k.Shift == e.Get("shiftKey").Bool() && k.Alt == e.Get("altKey").Bool() && k.Meta == e.Get("metaKey").Bool() {
					e.Call("preventDefault")
					e.Call("stopPropagation")
					b.fn()
					break
				}
			}
			return nil
		})
		js.Global().Get("document").Call("addEventListener", "keydown", shortcutListener)
	}
	shortcutBindings = append(shortcutBindings, b)
	return b
}

func (b *ShortcutBinding) SetEnabled(v bool) *ShortcutBinding  { b.enabled = v; return b }
func (b *ShortcutBinding) AllowInText(v bool) *ShortcutBinding { b.inText = v; return b }
func (b *ShortcutBinding) AllowRepeat(v bool) *ShortcutBinding { b.repeat = v; return b }

// Close releases the registration; it is safe to call more than once.
func (b *ShortcutBinding) Close() {
	if b.closed {
		return
	}
	b.closed = true
	for i, p := range shortcutBindings {
		if p == b {
			shortcutBindings = append(shortcutBindings[:i], shortcutBindings[i+1:]...)
			break
		}
	}
	if len(shortcutBindings) == 0 {
		js.Global().Get("document").Call("removeEventListener", "keydown", shortcutListener)
		shortcutListener.Release()
	}
}

// ActionCommand is a retained, reusable action for buttons, menus and keyboard
// shortcuts. It has one execution callback and an explicit enabled state.
type ActionCommand struct {
	label           string
	icon            IconValue
	enabled, closed bool
	fn              func()
	chord           KeyChord
	binding         *ShortcutBinding
	allowText       bool
}

// Command creates an enabled action. It does not execute until triggered.
func Command(label string) *ActionCommand                    { return &ActionCommand{label: label, enabled: true} }
func (c *ActionCommand) SetText(label string) *ActionCommand { c.label = label; c.refresh(); return c }
func (c *ActionCommand) Text() string                        { return c.label }
func (c *ActionCommand) Icon(icon IconValue) *ActionCommand  { c.icon = icon; c.refresh(); return c }
func (c *ActionCommand) OnExecute(fn func()) *ActionCommand  { c.fn = fn; return c }
func (c *ActionCommand) SetEnabled(v bool) *ActionCommand {
	c.enabled = v && !c.closed
	if c.binding != nil {
		c.binding.SetEnabled(c.enabled)
	}
	c.refresh()
	return c
}
func (c *ActionCommand) Enabled() bool { return c.enabled && !c.closed }

// Shortcut assigns a global chord. Calling it again replaces the old chord;
// an empty Key unregisters it. Close the command when its lifetime ends.
func (c *ActionCommand) Shortcut(chord KeyChord) *ActionCommand {
	if c.binding != nil {
		c.binding.Close()
		c.binding = nil
	}
	c.chord = chord
	if chord.Key != "" && !c.closed {
		c.binding = Shortcut(chord, func() { c.Execute() }).SetEnabled(c.Enabled()).AllowInText(c.allowText)
	}
	c.refresh()
	return c
}

// AllowShortcutInText opts into keyboard shortcuts inside input/edit contexts.
func (c *ActionCommand) AllowShortcutInText(v bool) *ActionCommand {
	c.allowText = v
	if c.binding != nil {
		c.binding.AllowInText(v)
	}
	return c
}

// Execute invokes the action only when enabled, reporting whether it ran.
func (c *ActionCommand) Execute() bool {
	if !c.Enabled() || c.fn == nil {
		return false
	}
	c.fn()
	return true
}

// MenuItem creates a menu entry linked to this command.
func (c *ActionCommand) MenuItem() MenuItem { return MenuItem{Command: c} }

// Close disables the command and releases its global shortcut.
func (c *ActionCommand) Close() {
	if c.closed {
		return
	}
	c.closed = true
	c.SetEnabled(false)
	if c.binding != nil {
		c.binding.Close()
		c.binding = nil
	}
	c.fn = nil
}

type commandView struct {
	command *ActionCommand
	node    dom.Element
	update  func()
}

var commandViews = map[*commandView]struct{}{}

func bindCommandView(node dom.Element, c *ActionCommand, update func()) {
	for v := range commandViews {
		if v.node.JSValue().Equal(node.JSValue()) {
			delete(commandViews, v)
		}
	}
	if c != nil {
		v := &commandView{c, node, update}
		commandViews[v] = struct{}{}
		update()
	}
}

func (c *ActionCommand) refresh() {
	for v := range commandViews {
		if v.command == c {
			v.update()
		}
	}
}

// Called by the existing subtree destruction path; reused/moved widgets retain
// their command binding and removed views never keep a Go reference alive.
func stopCommandViews(root dom.Element, includeSelf bool, keep ...dom.Element) {
	for v := range commandViews {
		if !root.Contains(v.node) || (!includeSelf && root.JSValue().Equal(v.node.JSValue())) {
			continue
		}
		preserve := false
		for _, k := range keep {
			if k.Contains(v.node) {
				preserve = true
				break
			}
		}
		if !preserve {
			delete(commandViews, v)
		}
	}
}

// Command binds the button's label, icon, enabled state and click action to a
// shared command. Passing nil unbinds it and clears the command click handler.
func (w *ButtonWidget) Command(c *ActionCommand) *ButtonWidget {
	w.command = c
	if c == nil {
		bindCommandView(w.node, nil, nil)
		w.OnClick(nil)
		w.node.RemoveAttr("aria-keyshortcuts")
		w.syncEnabled()
		return w
	}
	w.OnClick(func() { c.Execute() })
	bindCommandView(w.node, c, func() {
		w.SetText(c.label).Icon(c.icon)
		w.syncEnabled()
		if c.chord.Key == "" {
			w.node.RemoveAttr("aria-keyshortcuts")
		} else {
			w.node.Attr("aria-keyshortcuts", strings.ReplaceAll(c.chord.String(), "Ctrl+", "Control+"))
		}
	})
	return w
}
