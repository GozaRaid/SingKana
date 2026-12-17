package transliterate

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gojp/kana"
)

// moraTable maps Katakana morae (one rune, or a base rune plus a small
// kana) to modified-Hepburn romaji. gojp/kana is used as a fallback for
// anything not listed, but its output differs from Hepburn in several places
// (ン before vowels, ッチ, ー, ヲ, extended katakana), so the common morae are
// spelled out explicitly here and verified by the golden tests.
var moraTable = map[string]string{
	"ア": "a", "イ": "i", "ウ": "u", "エ": "e", "オ": "o",
	"カ": "ka", "キ": "ki", "ク": "ku", "ケ": "ke", "コ": "ko",
	"ガ": "ga", "ギ": "gi", "グ": "gu", "ゲ": "ge", "ゴ": "go",
	"サ": "sa", "シ": "shi", "ス": "su", "セ": "se", "ソ": "so",
	"ザ": "za", "ジ": "ji", "ズ": "zu", "ゼ": "ze", "ゾ": "zo",
	"タ": "ta", "チ": "chi", "ツ": "tsu", "テ": "te", "ト": "to",
	"ダ": "da", "ヂ": "ji", "ヅ": "zu", "デ": "de", "ド": "do",
	"ナ": "na", "ニ": "ni", "ヌ": "nu", "ネ": "ne", "ノ": "no",
	"ハ": "ha", "ヒ": "hi", "フ": "fu", "ヘ": "he", "ホ": "ho",
	"バ": "ba", "ビ": "bi", "ブ": "bu", "ベ": "be", "ボ": "bo",
	"パ": "pa", "ピ": "pi", "プ": "pu", "ペ": "pe", "ポ": "po",
	"マ": "ma", "ミ": "mi", "ム": "mu", "メ": "me", "モ": "mo",
	"ヤ": "ya", "ユ": "yu", "ヨ": "yo",
	"ラ": "ra", "リ": "ri", "ル": "ru", "レ": "re", "ロ": "ro",
	"ワ": "wa", "ヰ": "i", "ヱ": "e", "ヲ": "o",
	"ヴ": "vu",
	// Small kana on their own.
	"ァ": "a", "ィ": "i", "ゥ": "u", "ェ": "e", "ォ": "o",
	"ャ": "ya", "ュ": "yu", "ョ": "yo", "ヮ": "wa", "ヵ": "ka", "ヶ": "ke",

	// Yōon.
	"キャ": "kya", "キュ": "kyu", "キョ": "kyo",
	"ギャ": "gya", "ギュ": "gyu", "ギョ": "gyo",
	"シャ": "sha", "シュ": "shu", "ショ": "sho",
	"ジャ": "ja", "ジュ": "ju", "ジョ": "jo",
	"チャ": "cha", "チュ": "chu", "チョ": "cho",
	"ヂャ": "ja", "ヂュ": "ju", "ヂョ": "jo",
	"ニャ": "nya", "ニュ": "nyu", "ニョ": "nyo",
	"ヒャ": "hya", "ヒュ": "hyu", "ヒョ": "hyo",
	"ビャ": "bya", "ビュ": "byu", "ビョ": "byo",
	"ピャ": "pya", "ピュ": "pyu", "ピョ": "pyo",
	"ミャ": "mya", "ミュ": "myu", "ミョ": "myo",
	"リャ": "rya", "リュ": "ryu", "リョ": "ryo",

	// Extended katakana (loanwords).
	"シェ": "she", "ジェ": "je", "チェ": "che",
	"ティ": "ti", "ディ": "di", "トゥ": "tu", "ドゥ": "du",
	"テュ": "tyu", "デュ": "dyu",
	"ファ": "fa", "フィ": "fi", "フェ": "fe", "フォ": "fo", "フュ": "fyu",
	"ウィ": "wi", "ウェ": "we", "ウォ": "wo",
	"ヴァ": "va", "ヴィ": "vi", "ヴェ": "ve", "ヴォ": "vo", "ヴュ": "vyu",
	"ツァ": "tsa", "ツィ": "tsi", "ツェ": "tse", "ツォ": "tso",
	"クァ": "kwa", "クィ": "kwi", "クェ": "kwe", "クォ": "kwo", "グァ": "gwa",
	"イェ": "ye", "スィ": "si", "ズィ": "zi",
	"キェ": "kye", "ニェ": "nye", "ヒェ": "hye",
}

var macronOf = map[byte]string{'a': "ā", 'i': "ī", 'u': "ū", 'e': "ē", 'o': "ō"}

type moraKind int

const (
	moraNormal moraKind = iota
	moraSokuon          // ッ
	moraChoon           // ー
	moraN               // ン
)

type mora struct {
	kind  moraKind
	roma  string // romaji for moraNormal; raw text for unknown runes
	vowel bool   // roma is a bare vowel ("a", "i", "u", "e", "o")
}

// romaResult is the conversion of one Katakana reading.
type romaResult struct {
	Plain          string // no macrons; ー repeats the previous vowel
	Macron         string // with macrons (within this reading only)
	TrailingSokuon bool   // the reading ends in ッ (the doubled consonant is unknown)
	EndsWithN      bool   // the reading ends in ン
}

// toKatakana converts Hiragana to Katakana, leaving other runes alone.
func toKatakana(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'ぁ' && r <= 'ゖ' || r == 'ゝ' || r == 'ゞ' {
			return r + 0x60
		}
		return r
	}, s)
}

// toHiragana converts Katakana to Hiragana, leaving other runes (and ー) alone.
func toHiragana(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'ァ' && r <= 'ヶ' || r == 'ヽ' || r == 'ヾ' {
			return r - 0x60
		}
		return r
	}, s)
}

func isSmallKana(r rune) bool {
	switch r {
	case 'ァ', 'ィ', 'ゥ', 'ェ', 'ォ', 'ャ', 'ュ', 'ョ', 'ヮ':
		return true
	}
	return false
}

// segment splits a Katakana string into morae.
func segment(kata string) []mora {
	runes := []rune(kata)
	var out []mora
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch r {
		case 'ッ':
			out = append(out, mora{kind: moraSokuon})
			continue
		case 'ー', '〜', '～':
			// A wave dash inside a kana word is used as a long-vowel mark in lyrics.
			if len(out) > 0 && out[len(out)-1].kind == moraNormal {
				out = append(out, mora{kind: moraChoon})
				continue
			}
		case 'ン':
			out = append(out, mora{kind: moraN})
			continue
		}
		if i+1 < len(runes) && isSmallKana(runes[i+1]) {
			if ro, ok := moraTable[string(runes[i:i+2])]; ok {
				out = append(out, newMora(ro))
				i++
				continue
			}
		}
		if ro, ok := moraTable[string(r)]; ok {
			out = append(out, newMora(ro))
			continue
		}
		// Fallback: gojp/kana for any other kana, raw text for anything else.
		s := string(r)
		if unicode.In(r, unicode.Katakana, unicode.Hiragana) {
			if ro := kana.KanaToRomaji(s); ro != "" && ro != s {
				out = append(out, newMora(ro))
				continue
			}
		}
		out = append(out, mora{kind: moraNormal, roma: s})
	}
	return out
}

func newMora(ro string) mora {
	return mora{kind: moraNormal, roma: ro, vowel: len(ro) == 1 && strings.ContainsAny(ro, "aiueo")}
}

func isVowelByte(b byte) bool { return b == 'a' || b == 'i' || b == 'u' || b == 'e' || b == 'o' }

// nextRoma returns the romaji of the first normal mora at or after i.
func nextRoma(ms []mora, i int) string {
	if i < len(ms) && ms[i].kind == moraNormal {
		return ms[i].roma
	}
	return ""
}

// geminate returns the consonant to double before ro ("t" before "ch"), or "".
func geminate(ro string) string {
	if ro == "" {
		return ""
	}
	if strings.HasPrefix(ro, "ch") {
		return "t"
	}
	c := ro[0]
	if c >= 'a' && c <= 'z' && !isVowelByte(c) && c != 'n' {
		return string(c)
	}
	return ""
}

// convertKatakana converts a Katakana (or Hiragana) reading to romaji.
// keepFinalU disables the ou/uu macron for a final ウ (verb dictionary forms
// such as 思う → omou).
func convertKatakana(reading string, keepFinalU bool) romaResult {
	ms := segment(toKatakana(reading))
	var plain, mac strings.Builder
	// lastVowel tracks the vowel the macron output currently ends with
	// (0 if it does not end in an unmodified vowel of a normal mora).
	var lastVowel byte
	var res romaResult

	// replaceLastVowel swaps the trailing vowel of mac for its macron form.
	replaceLastVowel := func(v byte) {
		s := mac.String()
		mac.Reset()
		mac.WriteString(s[:len(s)-1])
		mac.WriteString(macronOf[v])
	}

	for i, m := range ms {
		switch m.kind {
		case moraSokuon:
			g := geminate(nextRoma(ms, i+1))
			plain.WriteString(g)
			mac.WriteString(g)
			lastVowel = 0
			if i == len(ms)-1 {
				res.TrailingSokuon = true
			}
		case moraChoon:
			if lastVowel != 0 {
				plain.WriteByte(lastVowel)
				replaceLastVowel(lastVowel)
			} else if s := plain.String(); s != "" && isVowelByte(s[len(s)-1]) {
				// Already lengthened (e.g. ーー): repeat in plain only.
				plain.WriteByte(s[len(s)-1])
			}
			lastVowel = 0
		case moraN:
			n := "n"
			if nx := nextRoma(ms, i+1); nx != "" && (isVowelByte(nx[0]) || nx[0] == 'y') {
				n = "n'"
			}
			plain.WriteString(n)
			mac.WriteString(n)
			lastVowel = 0
			if i == len(ms)-1 {
				res.EndsWithN = true
			}
		default:
			plain.WriteString(m.roma)
			isFinal := i == len(ms)-1
			merged := false
			if m.vowel && lastVowel != 0 {
				v := m.roma[0]
				switch {
				case v == 'u' && (lastVowel == 'o' || lastVowel == 'u') && !(isFinal && keepFinalU):
					merged = true
				case v == 'o' && lastVowel == 'o':
					merged = true
				case v == 'a' && lastVowel == 'a':
					merged = true
				}
			}
			if merged {
				replaceLastVowel(lastVowel)
				lastVowel = 0
				continue
			}
			mac.WriteString(m.roma)
			if r, _ := utf8.DecodeLastRuneInString(m.roma); r < utf8.RuneSelf && isVowelByte(byte(r)) {
				lastVowel = byte(r)
			} else {
				lastVowel = 0
			}
		}
	}
	res.Plain = plain.String()
	res.Macron = mac.String()
	return res
}
