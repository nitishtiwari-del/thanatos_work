package demucs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
)

// maxHeaderSize bounds the JSON header of a safetensors file, so that a file
// which is not safetensors at all is rejected instead of allocating wildly.
const maxHeaderSize = 100 << 20

type safeTensorEntry struct {
	Dtype       string   `json:"dtype"`
	Shape       []int    `json:"shape"`
	DataOffsets []uint64 `json:"data_offsets"`
}

// safeTensors is a parsed safetensors file with every tensor converted to
// float32.
type safeTensors struct {
	metadata map[string]string
	tensors  map[string]*tensor
}

func dtypeSize(dtype string) (int, error) {
	switch dtype {
	case "F16", "BF16":
		return 2, nil
	case "F32":
		return 4, nil
	case "F64":
		return 8, nil
	default:
		return 0, fmt.Errorf("unsupported tensor dtype %q", dtype)
	}
}

func float16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) << 31
	exp := uint32(h>>10) & 0x1f
	mant := uint32(h) & 0x3ff
	switch exp {
	case 0:
		if mant == 0 {
			return math.Float32frombits(sign)
		}
		v := float32(mant) * float32(math.Ldexp(1, -24))
		if sign != 0 {
			v = -v
		}
		return v
	case 31:
		return math.Float32frombits(sign | 0x7f800000 | mant<<13)
	default:
		return math.Float32frombits(sign | (exp+112)<<23 | mant<<13)
	}
}

func decodeTensor(dtype string, raw []byte, shape []int) *tensor {
	t := &tensor{shape: shape, data: make([]float32, numel(shape))}
	switch dtype {
	case "F16":
		for i := range t.data {
			t.data[i] = float16ToFloat32(binary.LittleEndian.Uint16(raw[2*i:]))
		}
	case "BF16":
		for i := range t.data {
			bits := uint32(binary.LittleEndian.Uint16(raw[2*i:])) << 16
			t.data[i] = math.Float32frombits(bits)
		}
	case "F32":
		for i := range t.data {
			t.data[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
		}
	case "F64":
		for i := range t.data {
			t.data[i] = float32(math.Float64frombits(binary.LittleEndian.Uint64(raw[8*i:])))
		}
	}
	return t
}

func readSafeTensors(r io.Reader) (*safeTensors, error) {
	var sizeBuf [8]byte
	if _, err := io.ReadFull(r, sizeBuf[:]); err != nil {
		return nil, fmt.Errorf("reading safetensors header size: %w", err)
	}
	headerSize := binary.LittleEndian.Uint64(sizeBuf[:])
	if headerSize == 0 || headerSize > maxHeaderSize {
		return nil, fmt.Errorf("invalid safetensors header size %d", headerSize)
	}
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, fmt.Errorf("reading safetensors header: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(header, &fields); err != nil {
		return nil, fmt.Errorf("parsing safetensors header: %w", err)
	}

	file := &safeTensors{metadata: map[string]string{}, tensors: map[string]*tensor{}}
	entries := map[string]safeTensorEntry{}
	for name, raw := range fields {
		if name == "__metadata__" {
			if err := json.Unmarshal(raw, &file.metadata); err != nil {
				return nil, fmt.Errorf("parsing safetensors metadata: %w", err)
			}
			continue
		}
		var entry safeTensorEntry
		if err := json.Unmarshal(raw, &entry); err != nil {
			return nil, fmt.Errorf("parsing safetensors entry %q: %w", name, err)
		}
		if len(entry.DataOffsets) != 2 || entry.DataOffsets[1] < entry.DataOffsets[0] {
			return nil, fmt.Errorf("invalid data offsets for tensor %q", name)
		}
		entries[name] = entry
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading safetensors data: %w", err)
	}
	for name, entry := range entries {
		size, err := dtypeSize(entry.Dtype)
		if err != nil {
			return nil, fmt.Errorf("tensor %q: %w", name, err)
		}
		start, end := entry.DataOffsets[0], entry.DataOffsets[1]
		if end > uint64(len(data)) {
			return nil, fmt.Errorf("tensor %q extends past the end of the file", name)
		}
		if uint64(numel(entry.Shape)*size) != end-start {
			return nil, fmt.Errorf("tensor %q has %d bytes for %d elements of shape %v", name, end-start, numel(entry.Shape), entry.Shape)
		}
		file.tensors[name] = decodeTensor(entry.Dtype, data[start:end], entry.Shape)
	}
	return file, nil
}

// tensorRequest is a tensor a model needs, with the shape it must have.
type tensorRequest struct {
	name  string
	shape []int
}

// loader fetches tensors by name, checking their shape. Every tensor the file
// does not hold is recorded, so that a file built for another architecture is
// reported in full rather than one name at a time.
type loader struct {
	file    *safeTensors
	prefix  string
	missing []tensorRequest
	err     error
}

func (l *loader) fail(err error) {
	if l.err == nil {
		l.err = err
	}
}

func (l *loader) get(name string, shape ...int) *tensor {
	full := l.prefix + name
	t, ok := l.file.tensors[full]
	if !ok {
		l.missing = append(l.missing, tensorRequest{name: full, shape: shape})
		l.fail(fmt.Errorf("missing tensor %q", full))
		return newTensor(shape...)
	}
	if !sameShape(t.shape, shape) {
		l.fail(fmt.Errorf("tensor %q has shape %v, expected %v", full, t.shape, shape))
		return newTensor(shape...)
	}
	return t
}

func (l *loader) vector(name string, size int) []float32 {
	return l.get(name, size).data
}
