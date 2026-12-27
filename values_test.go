package dalgo2d1

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestWireBlob(t *testing.T) {
	raw := []byte{0, 255}
	tag := blobValue(raw)
	if tag.Type != "blob" || tag.Base64 != "AP8=" {
		t.Fatalf("encoded tag = %+v", tag)
	}
	wire := map[string]any{"$type": tag.Type, "base64": tag.Base64}
	got, err := fromWireValue(wire, true)
	if err != nil || !reflect.DeepEqual(got, raw) {
		t.Fatalf("decoded = %v, %v", got, err)
	}
	for _, bad := range []any{
		[]any{wire}, map[string]any{"value": wire},
		map[string]any{"$type": "blob", "base64": false},
		map[string]any{"$type": "blob", "base64": "not base64"},
		map[string]any{"$type": "blob", "base64": "AP9="},
		map[string]any{"$type": "other", "base64": "AP8="}, raw,
	} {
		if _, err := fromWireValue(bad, true); !errors.Is(err, ErrInvalidResponse) {
			t.Errorf("accepted %#v or returned wrong error: %v", bad, err)
		}
	}
}

func TestWireNumbers(t *testing.T) {
	for _, v := range []json.Number{"9007199254740991", "-9007199254740991", "1.25", "2e3"} {
		obj := map[string]any{"items": []any{nil, true, "s", v}}
		got, err := fromWireValue(obj, false)
		if err != nil || !reflect.DeepEqual(got, obj) {
			t.Errorf("%s decoded as %#v, %v", v, got, err)
		}
	}
	for _, v := range []json.Number{"9007199254740992", "-9007199254740992", "1e20", "NaN", "1e999", "bad"} {
		if _, err := fromWireValue(v, false); !errors.Is(err, ErrInvalidResponse) {
			t.Errorf("%s: expected invalid response, got %v", v, err)
		}
	}
}
