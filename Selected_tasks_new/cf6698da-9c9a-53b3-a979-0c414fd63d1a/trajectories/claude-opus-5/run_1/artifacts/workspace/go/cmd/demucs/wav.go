package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

const (
	formatPCM        = 1
	formatIEEEFloat  = 3
	formatExtensible = 0xfffe
)

// audio is a decoded multi channel signal indexed by channel and sample.
type audio struct {
	channels [][]float32
	rate     int
}

// readWAV decodes a PCM or IEEE float RIFF/WAVE file.
func readWAV(path string) (*audio, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) < 12 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, fmt.Errorf("%s is not a WAV file", path)
	}
	var (
		format     int
		channels   int
		rate       int
		bits       int
		data       []byte
		haveFormat bool
	)
	for offset := 12; offset+8 <= len(raw); {
		id := string(raw[offset : offset+4])
		size := int(binary.LittleEndian.Uint32(raw[offset+4 : offset+8]))
		body := offset + 8
		if size < 0 || body+size > len(raw) {
			size = len(raw) - body
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return nil, fmt.Errorf("%s has a truncated format chunk", path)
			}
			chunk := raw[body : body+size]
			format = int(binary.LittleEndian.Uint16(chunk[0:2]))
			channels = int(binary.LittleEndian.Uint16(chunk[2:4]))
			rate = int(binary.LittleEndian.Uint32(chunk[4:8]))
			bits = int(binary.LittleEndian.Uint16(chunk[14:16]))
			if format == formatExtensible && size >= 26 {
				format = int(binary.LittleEndian.Uint16(chunk[24:26]))
			}
			haveFormat = true
		case "data":
			data = raw[body : body+size]
		}
		offset = body + size
		if size%2 == 1 {
			offset++
		}
	}
	if !haveFormat || data == nil {
		return nil, fmt.Errorf("%s has no audio data", path)
	}
	if channels <= 0 || rate <= 0 {
		return nil, fmt.Errorf("%s has an invalid format", path)
	}
	samples, err := decodeSamples(data, format, bits)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	frames := len(samples) / channels
	out := &audio{channels: make([][]float32, channels), rate: rate}
	for c := range out.channels {
		out.channels[c] = make([]float32, frames)
		for i := 0; i < frames; i++ {
			out.channels[c][i] = samples[i*channels+c]
		}
	}
	return out, nil
}

func decodeSamples(data []byte, format, bits int) ([]float32, error) {
	switch {
	case format == formatPCM && bits == 8:
		out := make([]float32, len(data))
		for i, v := range data {
			out[i] = (float32(v) - 128) / 128
		}
		return out, nil
	case format == formatPCM && bits == 16:
		out := make([]float32, len(data)/2)
		for i := range out {
			out[i] = float32(int16(binary.LittleEndian.Uint16(data[2*i:]))) / 32768
		}
		return out, nil
	case format == formatPCM && bits == 24:
		out := make([]float32, len(data)/3)
		for i := range out {
			chunk := data[3*i : 3*i+3]
			value := int32(chunk[0]) | int32(chunk[1])<<8 | int32(chunk[2])<<16
			if value&0x800000 != 0 {
				value -= 1 << 24
			}
			out[i] = float32(value) / 8388608
		}
		return out, nil
	case format == formatPCM && bits == 32:
		out := make([]float32, len(data)/4)
		for i := range out {
			out[i] = float32(int32(binary.LittleEndian.Uint32(data[4*i:]))) / 2147483648
		}
		return out, nil
	case format == formatIEEEFloat && bits == 32:
		out := make([]float32, len(data)/4)
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
		}
		return out, nil
	case format == formatIEEEFloat && bits == 64:
		out := make([]float32, len(data)/8)
		for i := range out {
			out[i] = float32(math.Float64frombits(binary.LittleEndian.Uint64(data[8*i:])))
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported WAV format %d with %d bits per sample", format, bits)
}

// writeWAV writes a signal as 32 bit float or 16 bit PCM.
func writeWAV(path string, channels [][]float32, rate int, int16PCM bool) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()

	numChannels := len(channels)
	frames := 0
	if numChannels > 0 {
		frames = len(channels[0])
	}
	bits := 32
	format := formatIEEEFloat
	if int16PCM {
		bits = 16
		format = formatPCM
	}
	blockAlign := numChannels * bits / 8
	dataSize := frames * blockAlign

	header := make([]byte, 0, 44)
	header = append(header, "RIFF"...)
	header = binary.LittleEndian.AppendUint32(header, uint32(36+dataSize))
	header = append(header, "WAVE"...)
	header = append(header, "fmt "...)
	header = binary.LittleEndian.AppendUint32(header, 16)
	header = binary.LittleEndian.AppendUint16(header, uint16(format))
	header = binary.LittleEndian.AppendUint16(header, uint16(numChannels))
	header = binary.LittleEndian.AppendUint32(header, uint32(rate))
	header = binary.LittleEndian.AppendUint32(header, uint32(rate*blockAlign))
	header = binary.LittleEndian.AppendUint16(header, uint16(blockAlign))
	header = binary.LittleEndian.AppendUint16(header, uint16(bits))
	header = append(header, "data"...)
	header = binary.LittleEndian.AppendUint32(header, uint32(dataSize))
	if _, err := file.Write(header); err != nil {
		return err
	}

	body := make([]byte, 0, dataSize)
	for i := 0; i < frames; i++ {
		for c := 0; c < numChannels; c++ {
			value := channels[c][i]
			if int16PCM {
				if value > 1 {
					value = 1
				}
				if value < -1 {
					value = -1
				}
				body = binary.LittleEndian.AppendUint16(body, uint16(int16(value*32767)))
			} else {
				body = binary.LittleEndian.AppendUint32(body, math.Float32bits(value))
			}
		}
	}
	_, err = file.Write(body)
	return err
}
