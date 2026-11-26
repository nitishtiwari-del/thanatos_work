package demucs

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

// This file implements the WAV reading and writing used by the command line
// tool: PCM of 8, 16, 24 or 32 bits and IEEE float of 32 or 64 bits on input,
// 32 bit float and 16 bit PCM on output, with the libsndfile sample scale
// conventions used by the reference implementation.

// Audio is decoded audio: channels indexed [channel][sample].
type wavAudio struct {
	Channels   [][]float32
	SampleRate int
}

func (a *wavAudio) Length() int {
	if len(a.Channels) == 0 {
		return 0
	}
	return len(a.Channels[0])
}

// ReadWAV reads a WAV file and decodes it to float32 samples.
func ReadWAV(r io.Reader) (*wavAudio, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("cannot read wav file: %w", err)
	}
	if len(raw) < 12 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, errors.New("not a RIFF/WAVE file")
	}
	pos := 12
	var (
		format      uint16
		channels    uint16
		sampleRate  uint32
		bitsPerSamp uint16
		data        []byte
	)
	seenFmt := false
	for pos+8 <= len(raw) {
		id := string(raw[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		body := pos + 8
		if body+size > len(raw) {
			return nil, errors.New("truncated wav file")
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return nil, errors.New("invalid wav fmt chunk")
			}
			format = binary.LittleEndian.Uint16(raw[body : body+2])
			channels = binary.LittleEndian.Uint16(raw[body+2 : body+4])
			sampleRate = binary.LittleEndian.Uint32(raw[body+4 : body+8])
			bitsPerSamp = binary.LittleEndian.Uint16(raw[body+14 : body+16])
			if format == 0xFFFE {
				// WAVE_FORMAT_EXTENSIBLE: the effective format is the first
				// field of the subformat GUID.
				if size < 40 {
					return nil, errors.New("invalid extensible wav fmt chunk")
				}
				format = binary.LittleEndian.Uint16(raw[body+24 : body+26])
			}
			seenFmt = true
		case "data":
			data = raw[body : body+size]
		}
		pos = body + size
		if size%2 == 1 {
			pos++
		}
	}
	if !seenFmt {
		return nil, errors.New("wav file has no fmt chunk")
	}
	if data == nil {
		return nil, errors.New("wav file has no data chunk")
	}
	if channels == 0 {
		return nil, errors.New("wav file has no channels")
	}
	if sampleRate == 0 {
		return nil, errors.New("wav file has a zero sample rate")
	}
	bytesPerSample := (int(bitsPerSamp) + 7) / 8
	if bytesPerSample == 0 {
		return nil, errors.New("wav file has a zero bit depth")
	}
	frameSize := int(channels) * bytesPerSample
	if len(data)%frameSize != 0 {
		// Trailing partial frame: decode only the complete frames.
		data = data[:len(data)/frameSize*frameSize]
	}
	frames := len(data) / frameSize
	out := &wavAudio{SampleRate: int(sampleRate)}
	for c := 0; c < int(channels); c++ {
		out.Channels = append(out.Channels, make([]float32, frames))
	}
	for f := 0; f < frames; f++ {
		for c := 0; c < int(channels); c++ {
			base := f*frameSize + c*bytesPerSample
			var v float64
			switch {
			case format == 3 && bitsPerSamp == 32:
				v = float64(math.Float32frombits(binary.LittleEndian.Uint32(data[base : base+4])))
			case format == 3 && bitsPerSamp == 64:
				v = math.Float64frombits(binary.LittleEndian.Uint64(data[base : base+8]))
			case format == 1 && bitsPerSamp == 8:
				v = (float64(data[base]) - 128) / 128
			case format == 1 && bitsPerSamp == 16:
				v = float64(int16(binary.LittleEndian.Uint16(data[base:base+2]))) / 32768
			case format == 1 && bitsPerSamp == 24:
				u := uint32(data[base]) | uint32(data[base+1])<<8 | uint32(data[base+2])<<16
				v = float64(u) - 8388608
				v /= 8388608
			case format == 1 && bitsPerSamp == 32:
				v = float64(int32(binary.LittleEndian.Uint32(data[base:base+4]))) / 2147483648
			default:
				return nil, fmt.Errorf("unsupported wav format %d with %d bits per sample", format, bitsPerSamp)
			}
			out.Channels[c][f] = float32(v)
		}
	}
	return out, nil
}

// writeWAVHeader writes the RIFF header for the given format.
func writeWAVHeader(w io.Writer, format uint16, channels, sampleRate, bitsPerSample, dataLen int) error {
	blockAlign := channels * bitsPerSample / 8
	byteRate := sampleRate * blockAlign
	header := make([]byte, 44)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(36+dataLen))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16)
	binary.LittleEndian.PutUint16(header[20:22], format)
	binary.LittleEndian.PutUint16(header[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(header[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(header[28:32], uint32(byteRate))
	binary.LittleEndian.PutUint16(header[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(header[34:36], uint16(bitsPerSample))
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], uint32(dataLen))
	_, err := w.Write(header)
	return err
}

// WriteWAVFloat32 writes the audio, indexed [channel][sample], as a 32 bit
// IEEE float WAV file with interleaved frames.
func WriteWAVFloat32(w io.Writer, channels int, sampleRate int, samples [][]float32) error {
	frames := 0
	if len(samples) > 0 {
		frames = len(samples[0])
	}
	if err := writeWAVHeader(w, 3, channels, sampleRate, 32, frames*channels*4); err != nil {
		return err
	}
	buf := make([]byte, 4)
	for i := 0; i < frames; i++ {
		for c := 0; c < channels; c++ {
			binary.LittleEndian.PutUint32(buf, math.Float32bits(samples[c][i]))
			if _, err := w.Write(buf); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteWAVInt16 writes the audio, indexed [channel][sample], as a 16 bit PCM
// WAV file, clamping the samples to [-1, 1] and scaling by 32767 as the
// reference tool does.
func WriteWAVInt16(w io.Writer, channels int, sampleRate int, samples [][]float32) error {
	frames := 0
	if len(samples) > 0 {
		frames = len(samples[0])
	}
	if err := writeWAVHeader(w, 1, channels, sampleRate, 16, frames*channels*2); err != nil {
		return err
	}
	buf := make([]byte, 2)
	for i := 0; i < frames; i++ {
		for c := 0; c < channels; c++ {
			v := float64(samples[c][i])
			if v > 1 {
				v = 1
			}
			if v < -1 {
				v = -1
			}
			iv := int16(int32(v * 32767))
			binary.LittleEndian.PutUint16(buf, uint16(iv))
			if _, err := w.Write(buf); err != nil {
				return err
			}
		}
	}
	return nil
}
