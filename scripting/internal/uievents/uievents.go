package uievents

import (
	"github.com/gost-dom/browser/internal/uievents"
	"github.com/gost-dom/browser/scripting/internal/codec"
	js "github.com/gost-dom/browser/scripting/internal/js"
)

func decodePointerEventInit[T any](
	_ js.Scope[T], _ js.Object[T], _ *uievents.PointerEventInit,
) error {
	return nil
}

func decodeMouseEventInit[T any](_ js.Scope[T], _ js.Object[T], _ *uievents.MouseEventInit) error {
	return nil
}

func decodeUIEventInit[T any](_ js.Scope[T], _ js.Object[T], _ *uievents.UIEventInit) error {
	return nil
}

func KeyboardEvent_getModifierState[T any](cbCtx js.CallbackContext[T]) (res js.Value[T], err error) {
	eventInit, err := codec.RetrieveEventInit[uievents.KeyboardEventInit](cbCtx)
	if err != nil {
		return nil, err
	}
	keyArg, err := js.ConsumeArgument(cbCtx, "keyArg", nil, codec.DecodeString)
	if err != nil {
		return nil, err
	}
	return codec.EncodeBoolean(cbCtx, eventInit.GetModifierState(keyArg))
}
