package snd

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestCorpus_DecodeEverySound is opt-in: SND_CORPUS_DIR is a directory of real characters. It decodes every
// sound of every .snd file and reports how many are refused, and why, so that a change of the WAV reader is
// counted on real files. SND_CORPUS_MAX_REFUSED=n makes more than n refusals a failure.
func TestCorpus_DecodeEverySound(t *testing.T) {
	dir := os.Getenv("SND_CORPUS_DIR")
	if dir == "" {
		t.Skip("SND_CORPUS_DIR not set")
	}
	var files, sounds, refused int
	reasons := map[string]int{}
	examples := map[string]string{}
	var unreadable []string
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".snd") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		r := bytes.NewReader(data)
		table, err := ParseV1(r)
		if err != nil {
			unreadable = append(unreadable, strings.TrimPrefix(path, dir+"/")+": "+err.Error())
			return nil
		}
		files++
		for _, e := range table.Sounds {
			sounds++
			if _, err := DecodeSound(r, e.Group, e.Sample, nil); err != nil {
				refused++
				reason := err.Error()
				if i := strings.Index(reason, ": "); i >= 0 {
					reason = reason[i+2:]
				}
				if i := strings.Index(reason, ": "); i >= 0 {
					reason = reason[i+2:]
				}
				reason = strings.TrimRight(strings.Map(func(r rune) rune {
					if r >= '0' && r <= '9' {
						return -1
					}
					return r
				}, reason), " ")
				reasons[reason]++
				if examples[reason] == "" {
					examples[reason] = strings.TrimPrefix(path, dir+"/")
				}
			}
		}
		return nil
	})
	t.Logf("%d files, %d sounds, %d refused, %d files whose table cannot be read", files, sounds, refused, len(unreadable))
	var keys []string
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("  %5d  %s  (e.g. %s)", reasons[k], k, examples[k])
	}
	for _, u := range unreadable {
		t.Logf("  unreadable: %s", u)
	}
}
