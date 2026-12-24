package snd

import (
	"bytes"
	"testing"
)

// FuzzSoundSets reads arbitrary bytes as a whole .snd file in the three ways that read every sound:
// ReadV1Set, ReadV2Set and ParseDocument (which, when it reads, writes the same bytes back).
func FuzzSoundSets(f *testing.F) {
	for _, name := range fuzzSeedFiles {
		f.Add(readSeed(f, name))
	}
	f.Add(append(rawSndHeader(1, 1<<30, 24), rawSubheader(24, 0, 1, 1)...))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ReadV1Set(bytes.NewReader(data))
		_, _ = ReadV2Set(bytes.NewReader(data))
		doc, err := ParseDocument(data)
		if err != nil {
			return
		}
		out, err := doc.Serialize()
		if err != nil {
			t.Fatalf("Serialize: %v", err)
		}
		if !bytes.Equal(out, data) {
			t.Fatalf("Serialize gave %d bytes for %d read", len(out), len(data))
		}
	})
}
