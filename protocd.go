package gojq

import (
	"encoding/base64"
	"strconv"
	"unicode/utf8"

	"github.com/richardartoul/molecule"
	"github.com/richardartoul/molecule/src/codec"
)

// funcProtocd decodes a protobuf-encoded byte string into a jq value without a
// schema, mirroring the behavior of `protoc --decode_raw`. The input is the raw
// wire-format bytes, so the common invocation is `@base64d | protocd`.
//
// Fields become object keys named by their field number (as a string, since jq
// object keys are strings). A field that appears more than once collapses into an
// array in encounter order. Length-delimited (bytes) fields are ambiguous without
// a schema, so we guess: try to decode them as a nested message first, fall back
// to a UTF-8 string, and fall back again to base64 when the bytes aren't text.
func funcProtocd(v any) any {
	s, ok := v.(string)
	if !ok {
		return &func0TypeError{"protocd", v}
	}
	msg, err := decodeProtobuf([]byte(s))
	if err != nil {
		return &func0WrapError{"protocd", v, err}
	}
	return msg
}

func decodeProtobuf(buf []byte) (map[string]any, error) {
	// Collect every value per field in encounter order so repeated fields can be
	// turned into arrays afterward.
	fields := map[int32][]any{}
	var order []int32
	err := molecule.MessageEach(codec.NewBuffer(buf), func(field int32, value molecule.Value) (bool, error) {
		if _, seen := fields[field]; !seen {
			order = append(order, field)
		}
		fields[field] = append(fields[field], protobufValue(value))
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(order))
	for _, field := range order {
		key := strconv.Itoa(int(field))
		if vs := fields[field]; len(vs) == 1 {
			out[key] = vs[0]
		} else {
			out[key] = vs
		}
	}
	return out, nil
}

func protobufValue(value molecule.Value) any {
	switch value.WireType {
	case codec.WireVarint, codec.WireFixed64, codec.WireFixed32:
		return int(value.Number)
	case codec.WireBytes:
		return protobufBytes(value.Bytes)
	default:
		// Groups (WireStartGroup/WireEndGroup) are deprecated and unsupported by
		// molecule; surface the raw number rather than dropping the field.
		return int(value.Number)
	}
}

func protobufBytes(b []byte) any {
	if len(b) == 0 {
		return ""
	}
	// Prefer a nested message: if the bytes parse cleanly as protobuf, treat them
	// as an embedded message. This matches `--decode_raw`, which recurses first.
	if msg, err := decodeProtobuf(b); err == nil && len(msg) > 0 {
		return msg
	}
	if utf8.Valid(b) {
		return string(b)
	}
	return base64.StdEncoding.EncodeToString(b)
}
