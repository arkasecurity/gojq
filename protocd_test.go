package gojq

import (
	"reflect"
	"testing"
)

func TestFuncProtocd(t *testing.T) {
	testCases := []struct {
		name     string
		input    string // raw protobuf wire bytes
		expected any
	}{
		{
			name:     "varint field",
			input:    "\x08\x96\x01", // field 1 = varint 150
			expected: map[string]any{"1": 150},
		},
		{
			name:     "string field",
			input:    "\x0a\x07testing", // field 1 = "testing"
			expected: map[string]any{"1": "testing"},
		},
		{
			name:     "nested message",
			input:    "\x1a\x03\x08\x96\x01", // field 3 = { field 1 = 150 }
			expected: map[string]any{"3": map[string]any{"1": 150}},
		},
		{
			name:     "repeated field becomes array",
			input:    "\x08\x01\x08\x02", // field 1 = 1, field 1 = 2
			expected: map[string]any{"1": []any{1, 2}},
		},
		{
			name:     "non-utf8 bytes fall back to base64",
			input:    "\x0a\x02\xff\xfe", // field 1 = bytes(0xff 0xfe)
			expected: map[string]any{"1": "//4="},
		},
		{
			name:     "empty message",
			input:    "",
			expected: map[string]any{},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := funcProtocd(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Errorf("protocd(%q): got %#v, want %#v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestFuncProtocdTypeError(t *testing.T) {
	got := funcProtocd(42)
	if _, ok := got.(error); !ok {
		t.Errorf("protocd(42): expected an error, got %#v", got)
	}
}
