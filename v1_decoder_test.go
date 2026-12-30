package snd

import (
	"encoding/binary"
	"slices"
	"strings"
	"testing"
)

// buildWAV assembles a minimal RIFF/WAVE blob with a "fmt " chunk (PCM,
// format tag 1) and a "data" chunk holding raw sample bytes.
func buildWAV(t *testing.T, channels, sampleRate, bitsPerSample int, data []byte) []byte {
	t.Helper()

	fmtChunk := make([]byte, 16)
	binary.LittleEndian.PutUint16(fmtChunk[0:2], 1) // PCM
	binary.LittleEndian.PutUint16(fmtChunk[2:4], uint16(channels))
	binary.LittleEndian.PutUint32(fmtChunk[4:8], uint32(sampleRate))
	blockAlign := channels * bitsPerSample / 8
	binary.LittleEndian.PutUint32(fmtChunk[8:12], uint32(sampleRate*blockAlign))
	binary.LittleEndian.PutUint16(fmtChunk[12:14], uint16(blockAlign))
	binary.LittleEndian.PutUint16(fmtChunk[14:16], uint16(bitsPerSample))

	var buf []byte
	buf = append(buf, []byte("RIFF")...)
	buf = append(buf, 0, 0, 0, 0) // filled in below
	buf = append(buf, []byte("WAVE")...)

	buf = append(buf, []byte("fmt ")...)
	buf = appendUint32(buf, uint32(len(fmtChunk)))
	buf = append(buf, fmtChunk...)

	buf = append(buf, []byte("data")...)
	buf = appendUint32(buf, uint32(len(data)))
	buf = append(buf, data...)
	if len(data)%2 == 1 {
		buf = append(buf, 0)
	}

	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(buf)-8))
	return buf
}

func appendUint32(b []byte, v uint32) []byte {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	return append(b, tmp[:]...)
}

func TestDecodeV1Sound_Decodes16BitStereoPCM(t *testing.T) {
	samples := []int16{-100, 200, 30000, -30000}
	raw := make([]byte, 8) // 2 frames * 2 channels * 2 bytes
	for i, s := range samples {
		binary.LittleEndian.PutUint16(raw[i*2:i*2+2], uint16(s))
	}
	wav := buildWAV(t, 2, 44100, 16, raw)

	data := buildV1File(t, []v1TestEntry{{group: 0, sample: 0, payload: wav}})
	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}

	sound, err := DecodeV1Sound(readerAtBytes(data), table, 0, 0)
	if err != nil {
		t.Fatalf("DecodeV1Sound: unexpected error: %v", err)
	}

	if sound.Channels != 2 {
		t.Errorf("Channels = %d, want 2", sound.Channels)
	}
	if sound.SampleRate != 44100 {
		t.Errorf("SampleRate = %d, want 44100", sound.SampleRate)
	}
	if sound.BitsPerSample != 16 {
		t.Errorf("BitsPerSample = %d, want 16", sound.BitsPerSample)
	}

	want := []int16{-100, 200, 30000, -30000}
	if len(sound.PCM) != len(want) {
		t.Fatalf("len(PCM) = %d, want %d", len(sound.PCM), len(want))
	}
	for i, w := range want {
		if sound.PCM[i] != w {
			t.Errorf("PCM[%d] = %d, want %d", i, sound.PCM[i], w)
		}
	}
}

func TestDecodeV1Sound_Decodes8BitMonoPCM_CenteredAndScaledTo16Bit(t *testing.T) {
	// 8-bit WAV PCM is unsigned, centered at 128. 0 -> silence -> 0;
	// 255 (max) -> most positive; 0 (min) -> most negative.
	raw := []byte{128, 0, 255}
	wav := buildWAV(t, 1, 11025, 8, raw)

	data := buildV1File(t, []v1TestEntry{{group: 3, sample: 1, payload: wav}})
	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}

	sound, err := DecodeV1Sound(readerAtBytes(data), table, 3, 1)
	if err != nil {
		t.Fatalf("DecodeV1Sound: unexpected error: %v", err)
	}

	want := []int16{0, -32768, 32512}
	if len(sound.PCM) != len(want) {
		t.Fatalf("len(PCM) = %d, want %d", len(sound.PCM), len(want))
	}
	for i, w := range want {
		if sound.PCM[i] != w {
			t.Errorf("PCM[%d] = %d, want %d", i, sound.PCM[i], w)
		}
	}
}

func TestDecodeV1Sound_ReturnsError_WhenGroupSampleNotInTable(t *testing.T) {
	wav := buildWAV(t, 1, 11025, 16, []byte{0, 0})
	data := buildV1File(t, []v1TestEntry{{group: 0, sample: 0, payload: wav}})
	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}

	_, err = DecodeV1Sound(readerAtBytes(data), table, 9, 9)
	if err == nil {
		t.Fatal("DecodeV1Sound: expected an error for a (group, sample) not in the table, got nil")
	}
}

func TestDecodeV1Sound_ReturnsError_WhenBlobIsNotRIFFWAVE(t *testing.T) {
	data := buildV1File(t, []v1TestEntry{{group: 0, sample: 0, payload: []byte("not a wav file at all")}})
	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}

	_, err = DecodeV1Sound(readerAtBytes(data), table, 0, 0)
	if err == nil {
		t.Fatal("DecodeV1Sound: expected an error for a non-RIFF/WAVE blob, got nil")
	}
}

func TestDecodeV1Sound_ReturnsError_OnUnsupportedFormatTag(t *testing.T) {
	wav := buildWAV(t, 1, 11025, 16, []byte{0, 0, 0, 0})
	// Format tag lives at byte offset 20 in the RIFF stream (right after
	// "RIFF"+size+"WAVE"+"fmt "+size): set it to 17 (IMA ADPCM), which
	// this package does not support (see decision 001).
	binary.LittleEndian.PutUint16(wav[20:22], 17)

	data := buildV1File(t, []v1TestEntry{{group: 0, sample: 0, payload: wav}})
	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}

	_, err = DecodeV1Sound(readerAtBytes(data), table, 0, 0)
	if err == nil {
		t.Fatal("DecodeV1Sound: expected an error for an unsupported (non-PCM) format tag, got nil")
	}
}

func TestDecodeV1Sound_ReturnsError_OnTruncatedSampleData(t *testing.T) {
	wav := buildWAV(t, 1, 11025, 16, []byte{0, 0, 0, 0})
	data := buildV1File(t, []v1TestEntry{{group: 0, sample: 0, payload: wav}})

	// Truncate the file so the declared sound data does not fully fit.
	truncated := data[:len(data)-3]

	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}

	_, err = DecodeV1Sound(readerAtBytes(truncated), table, 0, 0)
	if err == nil {
		t.Fatal("DecodeV1Sound: expected an error for truncated sample data, got nil")
	}
}

func TestDecodeV1Sound_AllocatesLittle_WhenDeclaredLengthExceedsFile(t *testing.T) {
	data := append(rawSndHeader(1, 1, 24), rawSubheader(0, 0xFFFFFFF0, 1, 1)...)
	table, err := ParseV1(readerAtBytes(data))
	if err != nil {
		t.Fatalf("ParseV1: %v", err)
	}
	var decErr error
	got := allocatedBytes(func() { _, decErr = DecodeV1Sound(readerAtBytes(data), table, 1, 1) })
	if decErr == nil || !strings.Contains(decErr.Error(), "group 1, sample 1") {
		t.Fatalf("err = %v; want an error naming (group 1, sample 1)", decErr)
	}
	if got > 1<<20 {
		t.Errorf("DecodeV1Sound allocated %d bytes for a %d-byte file; want <= 1 MiB", got, len(data))
	}
}

// wavChunk builds one RIFF chunk header (id + declared size) followed by body.
func wavChunk(id string, declared uint32, body []byte) []byte {
	return append(appendUint32([]byte(id), declared), body...)
}

// wavBlobCases are hand-built malformed RIFF/WAVE blobs, each with the error
// text decodeWAVPCM must produce.
func wavBlobCases() map[string]struct {
	blob []byte
	want string
} {
	riff := func(chunks ...[]byte) []byte {
		b := []byte("RIFF\x00\x00\x00\x00WAVE")
		for _, c := range chunks {
			b = append(b, c...)
		}
		return b
	}
	fmt16 := wavChunk("fmt ", 16, make([]byte, 16))
	return map[string]struct {
		blob []byte
		want string
	}{
		"data-chunk-with-no-fmt-before-it": {riff(wavChunk("data", 0xFFFFFFF0, []byte{1, 2})), "missing fmt chunk"},
		"fmt-chunk-the-file-cuts":          {riff(wavChunk("fmt ", 16, make([]byte, 4))), `truncated "fmt " chunk`},
		"no-fmt-chunk":                     {riff(wavChunk("data", 2, []byte{1, 2})), "missing fmt chunk"},
		"fmt-chunk-shorter-than-16-bytes":  {riff(wavChunk("fmt ", 8, make([]byte, 8)), wavChunk("data", 2, []byte{1, 2})), "fmt chunk too short (8 bytes)"},
		"no-data-chunk":                    {riff(fmt16), "missing data chunk"},
	}
}

func TestDecodeWAVPCM_ReturnsSpecificError_ForMalformedChunks(t *testing.T) {
	for name, c := range wavBlobCases() {
		_, err := decodeWAVPCM(c.blob, 1, 1)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v; want it to contain %q", name, err, c.want)
		}
	}
}

// Ikemen GO's reader (beep's wav decoder) reads the chunks up to the "data" chunk and plays the data from
// there: what follows it is never read, a data chunk the file cuts plays what the file has, and a 16-bit
// data chunk of an odd size plays its whole frames. A census of 497 real .snd files had 211 sounds refused
// for these reasons although their audio was whole.
func TestDecodeWAVPCM_ReadsLikeIkemenGO_ChunksAfterTheDataAreNotRead(t *testing.T) {
	whole := buildWAV(t, 1, 11025, 16, []byte{1, 0, 2, 0, 3, 0})
	cases := map[string][]byte{
		"a LIST chunk the file cuts": append(append([]byte(nil), whole...), wavChunk("LIST", 100, []byte("INFOISFT"))...),
		"an ID3 chunk the file cuts": append(append([]byte(nil), whole...), wavChunk("ID3 ", 4000, []byte("ID3"))...),
		"a trailing byte":            append(append([]byte(nil), whole...), 0x7f),
	}
	for name, blob := range cases {
		got, err := decodeWAVPCM(blob, 1, 1)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(got.PCM) != 3 || got.PCM[2] != 3 {
			t.Errorf("%s: PCM = %v", name, got.PCM)
		}
	}
}

func TestDecodeWAVPCM_ReadsLikeIkemenGO_ADataChunkTheFileCutsPlaysWhatItHas(t *testing.T) {
	whole := buildWAV(t, 1, 11025, 16, []byte{1, 0, 2, 0, 3, 0, 4, 0})
	got, err := decodeWAVPCM(whole[:len(whole)-3], 1, 1) // 5 bytes left of the 8: two whole frames
	if err != nil {
		t.Fatalf("a cut data chunk: %v", err)
	}
	if len(got.PCM) != 2 || got.PCM[1] != 2 {
		t.Errorf("PCM = %v, want the first two samples", got.PCM)
	}
}

func TestDecodeWAVPCM_ReadsLikeIkemenGO_OddSized16BitDataPlaysItsWholeFrames(t *testing.T) {
	got, err := decodeWAVPCM(buildWAV(t, 1, 11025, 16, []byte{1, 0, 2, 0, 3}), 1, 1)
	if err != nil {
		t.Fatalf("odd-sized data: %v", err)
	}
	if len(got.PCM) != 2 {
		t.Errorf("PCM = %v, want 2 samples", got.PCM)
	}
}

// Sounds 21,0 and 21,1 of the fight.snd of Ikemen GO v1.0.0 are of 24 bits. A last sample the file cuts is left out.
func TestDecodeWAVPCM_ReadsLikeIkemenGO_24BitSamples(t *testing.T) {
	data := []byte{
		0xff, 0xff, 0x7f, // the highest
		0x00, 0x00, 0x80, // the lowest
		0x12, 0x34, 0x56,
		0xff, 0xfe, 0xff, // -257
		0x01, 0x02,
	}
	got, err := decodeWAVPCM(buildWAV(t, 1, 44100, 24, data), 21, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int16{32767, -32768, 0x5634, -2}; !slices.Equal(got.PCM, want) || got.BitsPerSample != 24 {
		t.Errorf("%d bits, %v, want 24, %v", got.BitsPerSample, got.PCM, want)
	}
}

// Ikemen GO stops at the data chunk, so a fmt chunk after it is never read.
func TestDecodeWAVPCM_ReadsLikeIkemenGO_AFmtChunkAfterTheDataIsMissing(t *testing.T) {
	blob := []byte("RIFF\x00\x00\x00\x00WAVE")
	blob = append(blob, wavChunk("data", 2, []byte{1, 0})...)
	blob = append(blob, wavChunk("fmt ", 16, make([]byte, 16))...)
	if _, err := decodeWAVPCM(blob, 1, 1); err == nil || !strings.Contains(err.Error(), "missing fmt chunk") {
		t.Errorf("err = %v, want a missing fmt chunk", err)
	}
}
