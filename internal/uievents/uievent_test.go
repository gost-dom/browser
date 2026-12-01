package uievents_test

import (
	"testing"

	"github.com/gost-dom/browser/internal/uievents"
	"github.com/stretchr/testify/assert"
)

func TestKeyboardEventInitGetModifierState(t *testing.T) {
	init := uievents.KeyboardEventInit{
		EventModifierInit: uievents.EventModifierInit{
			CtrlKey:            true,
			ShiftKey:           true,
			AltKey:             true,
			MetaKey:            true,
			ModifierAltGraph:   true,
			ModifierCapsLock:   true,
			ModifierFn:         true,
			ModifierFnLock:     true,
			ModifierHyper:      true,
			ModifierNumLock:    true,
			ModifierScrollLock: true,
			ModifierSuper:      true,
			ModifierSymbol:     true,
			ModifierSymbolLock: true,
		},
	}

	modifiers := []string{
		"Alt",
		"AltGraph",
		"CapsLock",
		"Control",
		"Fn",
		"FnLock",
		"Hyper",
		"Meta",
		"NumLock",
		"ScrollLock",
		"Shift",
		"Super",
		"Symbol",
		"SymbolLock",
	}
	for _, mod := range modifiers {
		assert.True(t, init.GetModifierState(mod), "expected %s to be true", mod)
	}

	assert.False(t, init.GetModifierState("Unknown"))
	assert.False(t, (uievents.KeyboardEventInit{}).GetModifierState("Control"))
}
