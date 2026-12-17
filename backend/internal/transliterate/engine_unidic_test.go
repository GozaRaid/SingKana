package transliterate

import (
	"encoding/json"
	"os"
	"testing"
)

type goldenCase struct {
	Name        string `json:"name"`
	Input       string `json:"input"`
	Romaji      string `json:"romaji"`
	RomajiPlain string `json:"romaji_plain"`
}

func TestMain(m *testing.M) {
	if err := Init(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []goldenCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 20 {
		t.Fatalf("need at least 20 golden cases, have %d", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got := TransliterateLine(c.Input)
			if got.Romaji != c.Romaji {
				t.Errorf("romaji(%q) = %q, want %q", c.Input, got.Romaji, c.Romaji)
			}
			if got.RomajiPlain != c.RomajiPlain {
				t.Errorf("romaji_plain(%q) = %q, want %q", c.Input, got.RomajiPlain, c.RomajiPlain)
			}
		})
	}
}

func TestTokensAndReadings(t *testing.T) {
	got := TransliterateLine("無敵の笑顔")
	want := []Token{
		{Surface: "無敵", Reading: "むてき", Romaji: "muteki", RomajiPlain: "muteki", HasKanji: true},
		{Surface: "の", Reading: "の", Romaji: "no", RomajiPlain: "no"},
		{Surface: "笑顔", Reading: "えがお", Romaji: "egao", RomajiPlain: "egao", HasKanji: true},
	}
	if len(got.Tokens) != len(want) {
		t.Fatalf("tokens = %+v", got.Tokens)
	}
	for i := range want {
		if got.Tokens[i] != want[i] {
			t.Errorf("token %d = %+v, want %+v", i, got.Tokens[i], want[i])
		}
	}
}

func TestNonJapaneseHasEmptyTokens(t *testing.T) {
	got := TransliterateLine("Hello world")
	if got.Romaji != "Hello world" || got.Tokens == nil || len(got.Tokens) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestKatakanaReadingToHiragana(t *testing.T) {
	got := TransliterateLine("メディア")
	if len(got.Tokens) != 1 || got.Tokens[0].Reading != "めでぃあ" || got.Tokens[0].HasKanji {
		t.Errorf("got %+v", got.Tokens)
	}
}

func TestConvertKatakanaRules(t *testing.T) {
	cases := []struct {
		in, plain, mac string
		keepU          bool
	}{
		{"キッテ", "kitte", "kitte", false},
		{"アッ", "a", "a", false},
		{"コーヒー", "koohii", "kōhī", false},
		{"キンエン", "kin'en", "kin'en", false},
		{"ホンヤ", "hon'ya", "hon'ya", false},
		{"オモウ", "omou", "omou", true},
		{"オモウ", "omou", "omō", false},
		{"ヲ", "o", "o", false},
		{"ヴ", "vu", "vu", false},
		{"ティ", "ti", "ti", false},
		{"おかあさん", "okaasan", "okāsan", false},
		{"エイゴ", "eigo", "eigo", false},
	}
	for _, c := range cases {
		r := convertKatakana(c.in, c.keepU)
		if r.Plain != c.plain || r.Macron != c.mac {
			t.Errorf("convertKatakana(%q, %v) = %q/%q, want %q/%q", c.in, c.keepU, r.Plain, r.Macron, c.plain, c.mac)
		}
	}
}
