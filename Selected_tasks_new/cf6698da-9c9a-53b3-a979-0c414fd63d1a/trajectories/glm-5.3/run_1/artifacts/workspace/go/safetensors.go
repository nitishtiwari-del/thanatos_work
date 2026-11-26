package demucs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
)

// tensorEntry is one entry of the safetensors header.
type tensorEntry struct {
	Dtype       string  `json:"dtype"`
	Shape       []int   `json:"shape"`
	DataOffsets []int64 `json:"data_offsets"`
}

// safeFile holds a parsed safetensors archive: the header metadata and the raw
// data block, from which tensors are decoded on demand.
type safeFile struct {
	metadata map[string]string
	order    []string
	entries  map[string]tensorEntry
	data     []byte
}

func parseSafetensors(raw []byte) (*safeFile, error) {
	if len(raw) < 8 {
		return nil, fmt.Errorf("safetensors: file is too short (%d bytes)", len(raw))
	}
	headerLen := binary.LittleEndian.Uint64(raw[:8])
	if headerLen > uint64(len(raw)-8) {
		return nil, fmt.Errorf("safetensors: truncated file (header length %d exceeds %d remaining bytes)",
			headerLen, len(raw)-8)
	}
	if headerLen == 0 {
		return nil, fmt.Errorf("safetensors: empty header")
	}
	header := raw[8 : 8+headerLen]
	var rawEntries map[string]json.RawMessage
	if err := json.Unmarshal(header, &rawEntries); err != nil {
		return nil, fmt.Errorf("safetensors: invalid header JSON: %w", err)
	}
	f := &safeFile{
		metadata: map[string]string{},
		entries:  map[string]tensorEntry{},
		data:     raw[8+headerLen:],
	}
	for name, rawEntry := range rawEntries {
		if name == "__metadata__" {
			var meta map[string]string
			if err := json.Unmarshal(rawEntry, &meta); err != nil {
				return nil, fmt.Errorf("safetensors: invalid __metadata__: %w", err)
			}
			for k, v := range meta {
				f.metadata[k] = v
			}
			continue
		}
		var e tensorEntry
		if err := json.Unmarshal(rawEntry, &e); err != nil {
			return nil, fmt.Errorf("safetensors: invalid entry for %q: %w", name, err)
		}
		if len(e.DataOffsets) != 2 {
			return nil, fmt.Errorf("safetensors: invalid data_offsets for %q", name)
		}
		begin, end := e.DataOffsets[0], e.DataOffsets[1]
		if begin < 0 || end < begin || end > int64(len(f.data)) {
			return nil, fmt.Errorf("safetensors: truncated file (tensor %q spans [%d, %d) but data block is %d bytes)",
				name, begin, end, len(f.data))
		}
		size := itemSize(e.Dtype)
		if size == 0 {
			return nil, fmt.Errorf("safetensors: unsupported dtype %q for tensor %q", e.Dtype, name)
		}
		want := int64(size)
		for _, d := range e.Shape {
			if d < 0 {
				return nil, fmt.Errorf("safetensors: negative dimension in tensor %q", name)
			}
			want *= int64(d)
		}
		if end-begin != want {
			return nil, fmt.Errorf("safetensors: data size mismatch for tensor %q: header says %d bytes, shape implies %d",
				name, end-begin, want)
		}
		f.entries[name] = e
		f.order = append(f.order, name)
	}
	return f, nil
}

func itemSize(dtype string) int {
	switch dtype {
	case "F64":
		return 8
	case "F32", "I32":
		return 4
	case "F16", "BF16", "I16", "U16":
		return 2
	case "I8", "U8", "BOOL":
		return 1
	}
	return 0
}

// rawTensor returns the raw bytes of a tensor, without decoding.
func (f *safeFile) rawTensor(name string) ([]byte, error) {
	e, ok := f.entries[name]
	if !ok {
		return nil, fmt.Errorf("missing tensor %q", name)
	}
	return f.data[e.DataOffsets[0]:e.DataOffsets[1]], nil
}

// f32 decodes the tensor with the given name to float32, converting from the
// stored dtype (float16 for the released model files).
func (f *safeFile) f32(name string) ([]float32, error) {
	raw, err := f.rawTensor(name)
	if err != nil {
		return nil, err
	}
	e := f.entries[name]
	switch e.Dtype {
	case "F32":
		out := make([]float32, len(raw)/4)
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
		}
		return out, nil
	case "F64":
		out := make([]float32, len(raw)/8)
		for i := range out {
			out[i] = float32(math.Float64frombits(binary.LittleEndian.Uint64(raw[8*i:])))
		}
		return out, nil
	case "F16":
		out := make([]float32, len(raw)/2)
		for i := range out {
			out[i] = halfToFloat32(binary.LittleEndian.Uint16(raw[2*i:]))
		}
		return out, nil
	case "BF16":
		out := make([]float32, len(raw)/2)
		for i := range out {
			bits32 := uint32(binary.LittleEndian.Uint16(raw[2*i:])) << 16
			out[i] = math.Float32frombits(bits32)
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported dtype %q for tensor %q", e.Dtype, name)
}

// halfToFloat32 converts an IEEE 754 half precision value to float32.
func halfToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1f
	frac := uint32(h) & 0x3ff
	var bits uint32
	switch {
	case exp == 0:
		if frac == 0 {
			bits = sign << 31
		} else {
			// Subnormal half value: normalize it.
			e := uint32(127 - 14)
			for frac&0x400 == 0 {
				frac <<= 1
				e--
			}
			frac &= 0x3ff
			bits = sign<<31 | e<<23 | frac<<13
		}
	case exp == 0x1f:
		bits = sign<<31 | 0xff<<23 | frac<<13
	default:
		bits = sign<<31 | (exp-15+127)<<23 | frac<<13
	}
	return math.Float32frombits(bits)
}

// prefixed returns a view of the file restricted to tensors carrying the given
// key prefix, with the prefix stripped from the names.
func (f *safeFile) prefixed(prefix string) *safeFile {
	out := &safeFile{metadata: f.metadata, entries: map[string]tensorEntry{}, data: f.data}
	for _, name := range f.order {
		e := f.entries[name]
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			stripped := name[len(prefix):]
			out.entries[stripped] = e
			out.order = append(out.order, stripped)
		}
	}
	return out
}

// hasPrefix reports whether any tensor uses the given key prefix.
func (f *safeFile) hasPrefix(prefix string) bool {
	for name := range f.entries {
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// stateLoader loads model weights from a safetensors file by PyTorch
// state_dict key, validating shapes as it goes.
type stateLoader struct {
	file   *safeFile
	prefix string
}

func newStateLoader(file *safeFile, prefix string) *stateLoader {
	view := file
	if prefix != "" {
		view = file.prefixed(prefix)
	}
	return &stateLoader{file: view, prefix: prefix}
}

func (l *stateLoader) shape(name string) []int {
	return l.file.entries[name].Shape
}

func (l *stateLoader) has(name string) bool {
	return l.file.entries[name].Shape != nil
}

// tensor decodes the named tensor and validates its shape. A zero entry in
// want matches any size on that dimension.
func (l *stateLoader) tensor(name string, want ...int) ([]float32, error) {
	shape := l.shape(name)
	if shape == nil {
		return nil, fmt.Errorf("missing weight %q in model file", l.prefix+name)
	}
	if len(shape) != len(want) {
		return nil, fmt.Errorf("weight %q has %d dimensions, expected %d", l.prefix+name, len(shape), len(want))
	}
	n := 1
	for i, d := range shape {
		if want[i] != 0 && d != want[i] {
			return nil, fmt.Errorf("weight %q has shape %v, expected %v", l.prefix+name, shape, want)
		}
		n *= d
	}
	t, err := l.file.f32(name)
	if err != nil {
		return nil, fmt.Errorf("weight %q: %w", l.prefix+name, err)
	}
	if len(t) != n {
		return nil, fmt.Errorf("weight %q: decoded %d values, expected %d", l.prefix+name, len(t), n)
	}
	return t, nil
}
