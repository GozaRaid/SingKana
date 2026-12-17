package lyrics

import (
	"testing"

	"github.com/singkana/backend/internal/transliterate"
)

func init() {
	if err := transliterate.Init(); err != nil {
		panic(err)
	}
}

func TestBuildSyncedJapanese(t *testing.T) {
	res := Build("abc", &Record{SyncedLyrics: "[00:12.50]私は花\n[00:15.00]"})
	if res.Status != StatusSynced || !res.IsJapanese || res.Source != "lrclib" || len(res.Lines) != 2 {
		t.Fatalf("got %+v", res)
	}
	l := res.Lines[0]
	if l.TimestampMs == nil || *l.TimestampMs != 12500 || l.Romaji != "watashi wa hana" || len(l.Tokens) == 0 {
		t.Errorf("line 0 = %+v", l)
	}
	if res.Lines[1].Original != "" {
		t.Errorf("empty line not kept: %+v", res.Lines[1])
	}
}

func TestBuildPlainEnglish(t *testing.T) {
	res := Build("abc", &Record{PlainLyrics: "Hello\nWorld"})
	if res.Status != StatusPlain || res.IsJapanese || len(res.Lines) != 2 {
		t.Fatalf("got %+v", res)
	}
	if res.Lines[0].TimestampMs != nil || res.Lines[0].Romaji != "Hello" || res.Lines[0].Tokens == nil {
		t.Errorf("line = %+v", res.Lines[0])
	}
}

func TestBuildDropsParallelRomanization(t *testing.T) {
	res := Build("k", &Record{SyncedLyrics: "[00:01.00]無敵の笑顔\n[00:01.00]Muteki no egao\n[00:03.00](You're my savior)\n[00:05.00]\n"})
	if len(res.Lines) != 3 {
		t.Fatalf("got %d lines: %+v", len(res.Lines), res.Lines)
	}
	if res.Lines[0].Original != "無敵の笑顔" || res.Lines[1].Original != "(You're my savior)" || res.Lines[2].Original != "" {
		t.Errorf("unexpected lines %+v", res.Lines)
	}
}
