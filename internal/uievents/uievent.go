package uievents

import "github.com/gost-dom/browser/dom/event"

type UIEvent = *event.Event

type UIEventInit struct {
	view event.EventTarget
}

type MouseEventInit struct {
	UIEventInit
	ScreenX int
	ScreenY int
}

type PointerEventInit struct {
	MouseEventInit
	PointerId int
}

type FocusEventInit struct {
	UIEventInit
	RelatedTarget event.EventTarget
}

type InputEventInit struct {
	UIEventInit
}

func NewUIEvent(type_ string) *event.Event {
	return &event.Event{Type: type_, Data: UIEventInit{}}
}

func NewPointerEvent(type_ string, init PointerEventInit) *event.Event {
	return &event.Event{Type: type_, Data: init}
}

func NewKeyboardEvent(type_ string, init KeyboardEventInit) *event.Event {
	return &event.Event{Type: type_, Data: init}
}

// GetModifierState returns the state of the specified modifier key.
func (e EventModifierInit) GetModifierState(keyArg string) bool {
	switch keyArg {
	case "Alt":
		return e.AltKey
	case "AltGraph":
		return e.ModifierAltGraph
	case "CapsLock":
		return e.ModifierCapsLock
	case "Control":
		return e.CtrlKey
	case "Fn":
		return e.ModifierFn
	case "FnLock":
		return e.ModifierFnLock
	case "Hyper":
		return e.ModifierHyper
	case "Meta":
		return e.MetaKey
	case "NumLock":
		return e.ModifierNumLock
	case "ScrollLock":
		return e.ModifierScrollLock
	case "Shift":
		return e.ShiftKey
	case "Super":
		return e.ModifierSuper
	case "Symbol":
		return e.ModifierSymbol
	case "SymbolLock":
		return e.ModifierSymbolLock
	default:
		return false
	}
}
