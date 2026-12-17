// This file converts Japanese lyric lines into Hiragana readings
// and Hepburn romaji (with and without macrons) using kagome's morphological
// analysis with the UniDic dictionary.
package transliterate

import (
	"strings"
	"sync"
	"unicode"

	"github.com/ikawaha/kagome-dict/uni"
	"github.com/ikawaha/kagome/v2/tokenizer"
	"golang.org/x/text/unicode/norm"
)

// Token is one morpheme of a line.
type Token struct {
	Surface     string `json:"surface"`
	Reading     string `json:"reading"` // Hiragana
	Romaji      string `json:"romaji"`
	RomajiPlain string `json:"romaji_plain"`
	HasKanji    bool   `json:"has_kanji"`
}

// Line is a transliterated lyric line.
type Line struct {
	Original    string  `json:"original"`
	Romaji      string  `json:"romaji"`
	RomajiPlain string  `json:"romaji_plain"`
	Tokens      []Token `json:"tokens"`
}

// UniDic feature indexes (see github.com/ikawaha/kagome-dict/uni).
// Note: index 6 (LForm) is the reading of the *lemma*, not of the surface:
// for 行っ it is イク, not イッ. readingOf rebuilds the surface reading.
const (
	featPOS      = 0
	featPOSSub1  = 1
	featConjForm = 5
	featLForm    = 6 // lemma reading, e.g. イク
	featLemma    = 7 // lemma, e.g. 行く
	featPron     = 9 // surface pronunciation, e.g. イッ (long vowels as ー)
)

var (
	tkOnce sync.Once
	tk     *tokenizer.Tokenizer
	tkErr  error
)

// Init loads the UniDic dictionary and builds the tokenizer. It is safe to call
// more than once; main calls it at startup so the first request is fast.
func Init() error {
	tkOnce.Do(func() {
		tk, tkErr = tokenizer.New(uni.Dict(), tokenizer.OmitBosEos())
	})
	return tkErr
}

// IsKana reports whether r is Hiragana or Katakana (including ー).
func IsKana(r rune) bool {
	return unicode.In(r, unicode.Hiragana, unicode.Katakana) || r == 'ー'
}

// IsKanji reports whether r is a CJK ideograph (including 々).
func IsKanji(r rune) bool {
	return unicode.Is(unicode.Han, r) || r == '々' || r == '〆'
}

// HasJapanese reports whether s contains any Kana or Kanji.
func HasJapanese(s string) bool {
	for _, r := range s {
		if IsKana(r) || IsKanji(r) {
			return true
		}
	}
	return false
}

// HasKana reports whether s contains any Hiragana or Katakana. It is used to
// decide whether a whole song is Japanese (Kanji alone may be Chinese).
func HasKana(s string) bool {
	for _, r := range s {
		if r != 'ー' && IsKana(r) {
			return true
		}
	}
	return false
}

func hasKanji(s string) bool {
	for _, r := range s {
		if IsKanji(r) {
			return true
		}
	}
	return false
}

func allKana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !IsKana(r) && r != '〜' && r != '～' {
			return false
		}
	}
	return true
}

// Normalize applies NFKC normalization (full-width ASCII → ASCII,
// half-width Katakana → full-width).
func Normalize(s string) string { return norm.NFKC.String(s) }

// punctMap converts Japanese punctuation to its romaji-text equivalent.
var punctMap = map[string]string{
	"、": ",", "。": ".", "・": " ", "「": "\"", "」": "\"", "『": "\"", "』": "\"",
	"〜": "~", "～": "~", "…": "...", "‥": "..", "【": "[", "】": "]", "〈": "<", "〉": ">",
	"《": "<<", "》": ">>", "〔": "(", "〕": ")", "　": " ",
}

func convertPunct(s string) string {
	if v, ok := punctMap[s]; ok {
		return v
	}
	var b strings.Builder
	for _, r := range s {
		if v, ok := punctMap[string(r)]; ok {
			b.WriteString(v)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isClosingPunct reports whether no space should be placed before s.
func isClosingPunct(s string) bool {
	r := []rune(s)[0]
	return strings.ContainsRune(",.!?;:)]}>、。！？」』）】〕》〉…‥~〜～'\"", r)
}

// isOpeningPunct reports whether no space should be placed after s.
func isOpeningPunct(s string) bool {
	r := []rune(s)
	return len(r) > 0 && strings.ContainsRune("([{<「『（【〔《〈", r[len(r)-1])
}

func isSpace(s string) bool {
	return strings.TrimFunc(s, unicode.IsSpace) == ""
}

// attaches reports whether a Japanese token joins the previous token without
// a space: auxiliary verbs, suffixes and the conjunctive particles
// て/で/ば/ちゃ (tabemashita, tabereba). Verbs/adjectives that are only
// "possibly dependent" (非自立可能) are handled in TransliterateLine, since
// UniDic tags common verbs such as 行く and いる that way.
func attaches(features []string, surface string) bool {
	pos := feature(features, featPOS)
	sub := feature(features, featPOSSub1)
	switch {
	case pos == "助動詞":
		return true
	case pos == "接尾辞":
		return true
	case pos == "助詞" && sub == "接続助詞":
		switch surface {
		case "て", "で", "ば", "ちゃ", "じゃ":
			return true
		}
	}
	return false
}

func feature(f []string, i int) string {
	if i < len(f) {
		return f[i]
	}
	return ""
}

// piece is a processed token plus the bookkeeping needed for joining.
type piece struct {
	tok      Token
	japanese bool
	space    bool
	attach   bool
	maybeDep bool // 非自立可能 verb/adjective: attaches after て/で (shiteiru)
	sokuon   bool // reading ends in ッ
	endsN    bool // reading ends in ン
}

// TransliterateLine converts one lyric line. Init must have been called.
func TransliterateLine(text string) Line {
	normalized := Normalize(text)
	line := Line{Original: normalized, Romaji: normalized, RomajiPlain: normalized, Tokens: []Token{}}
	if !HasJapanese(normalized) {
		return line
	}
	if err := Init(); err != nil {
		return line
	}

	var pieces []piece
	var prevTok *tokenizer.Token
	for _, t := range tk.Analyze(normalized, tokenizer.Normal) {
		if t.Class == tokenizer.DUMMY || t.Surface == "" {
			continue
		}
		pieces = append(pieces, buildPiece(t.Surface, fixInContext(prevTok, t)))
		prevTok = &t
	}

	var mac, plain strings.Builder
	prev := -1 // index of the previous non-space piece
	pendingSpace := false
	for i := range pieces {
		p := &pieces[i]
		if p.space {
			pendingSpace = true
			continue
		}
		sep := ""
		if prev >= 0 {
			pp := &pieces[prev]
			switch {
			case pendingSpace:
				sep = " "
			case isClosingPunct(p.tok.Surface):
			case isOpeningPunct(pp.tok.Surface):
			case p.japanese && p.attach && pp.japanese:
			case p.maybeDep && pp.japanese && isTeParticle(pp.tok.Surface):
			case pp.japanese || p.japanese:
				sep = " "
			}
			if sep == "" && pp.japanese && p.japanese {
				fixJoin(&mac, &plain, pp, p)
			}
		}
		if mac.Len() > 0 {
			mac.WriteString(sep)
			plain.WriteString(sep)
		}
		mac.WriteString(p.tok.Romaji)
		plain.WriteString(p.tok.RomajiPlain)
		prev = i
		pendingSpace = false
	}

	line.Tokens = make([]Token, len(pieces))
	for i := range pieces {
		line.Tokens[i] = pieces[i].tok
	}
	line.Romaji = collapseSpaces(mac.String())
	line.RomajiPlain = collapseSpaces(plain.String())
	return line
}

// fixJoin handles sound changes across an attached token boundary: a
// trailing ッ doubles the next consonant (行っ+た → itta) and a trailing ン
// before a vowel or y takes an apostrophe.
func fixJoin(mac, plain *strings.Builder, pp, p *piece) {
	next := p.tok.RomajiPlain
	if next == "" {
		return
	}
	add := ""
	if pp.sokuon {
		add = geminate(next)
		pp.sokuon = false
	} else if pp.endsN && (isVowelByte(next[0]) || next[0] == 'y') {
		add = "'"
	}
	if add == "" {
		return
	}
	mac.WriteString(add)
	plain.WriteString(add)
	pp.tok.Romaji += add
	pp.tok.RomajiPlain += add
}

func buildPiece(surface string, features []string) piece {
	p := piece{tok: Token{Surface: surface, Reading: surface, Romaji: surface, RomajiPlain: surface}}
	if isSpace(surface) {
		p.space = true
		p.tok.Romaji, p.tok.RomajiPlain = " ", " "
		return p
	}
	if !HasJapanese(surface) {
		out := convertPunct(surface)
		p.tok.Romaji, p.tok.RomajiPlain = out, out
		return p
	}

	p.japanese = true
	p.tok.HasKanji = hasKanji(surface)
	p.attach = attaches(features, surface)
	if feature(features, featPOSSub1) == "非自立可能" {
		switch feature(features, featPOS) {
		case "動詞", "形容詞":
			p.maybeDep = true
		}
	}

	reading := readingOf(surface, features)
	if reading == "" {
		// Unknown Kanji (names, rare words): leave as-is.
		return p
	}

	pos := feature(features, featPOS)
	kataReading := toKatakana(reading)
	p.tok.Reading = toHiragana(kataReading)

	if pos == "助詞" {
		switch kataReading {
		case "ハ":
			p.tok.Romaji, p.tok.RomajiPlain = "wa", "wa"
			return p
		case "ヘ":
			p.tok.Romaji, p.tok.RomajiPlain = "e", "e"
			return p
		case "ヲ":
			p.tok.Romaji, p.tok.RomajiPlain = "o", "o"
			return p
		}
	}

	conjForm := feature(features, featConjForm)
	keepFinalU := pos == "動詞" && (conjForm == "終止形-一般" || conjForm == "連体形-一般") && strings.HasSuffix(kataReading, "ウ")
	r := convertKatakana(kataReading, keepFinalU)
	p.tok.Romaji, p.tok.RomajiPlain = r.Macron, r.Plain
	p.sokuon = r.TrailingSokuon
	p.endsN = r.EndsWithN
	return p
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func isTeParticle(s string) bool {
	switch s {
	case "て", "で", "ちゃ", "じゃ":
		return true
	}
	return false
}

func valid(s string) bool { return s != "" && s != "*" }

// splitOkurigana splits s into its leading part and its trailing Kana run
// (行く → 行, く).
func splitOkurigana(s string) (stem, okuri string) {
	r := []rune(s)
	i := len(r)
	for i > 0 && IsKana(r[i-1]) {
		i--
	}
	return string(r[:i]), string(r[i:])
}

// fixInContext corrects UniDic analyses that depend on the previous token.
// It returns t's features, rewritten when a rule applies. In lyrics, the
// lattice often splits 時君 as counter + name suffix (あの時君は →
// ジ + クン) when the meaning is "toki kimi".
//   - 時 is read ジ only after a numeral (3時, 十時, 何時); otherwise トキ.
//   - 君 is the suffix クン only after a name (田中君) or an unknown word,
//     which is usually a name the dictionary lacks; otherwise the pronoun キミ.
func fixInContext(prev *tokenizer.Token, t tokenizer.Token) []string {
	f := t.Features()
	var pf []string
	if prev != nil {
		pf = prev.Features()
	}
	switch {
	case t.Surface == "時" && feature(f, featLForm) == "ジ":
		if feature(pf, featPOS) == "名詞" && feature(pf, featPOSSub1) == "数詞" {
			return f
		}
		return withReading(f, "名詞", "普通名詞", "トキ")
	case t.Surface == "君" && feature(f, featPOS) == "接尾辞" && feature(f, featLForm) == "クン":
		if prev == nil || prev.Class == tokenizer.UNKNOWN ||
			feature(pf, featPOSSub1) == "固有名詞" || allKatakana(prev.Surface) {
			return f
		}
		return withReading(f, "代名詞", "*", "キミ")
	}
	return f
}

// withReading returns a copy of f with a new part of speech and reading.
func withReading(f []string, pos, sub1, reading string) []string {
	out := make([]string, max(len(f), featPron+1))
	copy(out, f)
	out[featPOS], out[featPOSSub1] = pos, sub1
	out[featLForm], out[featPron] = reading, reading
	return out
}

// allKatakana reports whether s is written only in Katakana; such a word
// before 君 is most likely a name (ケン君).
func allKatakana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.Is(unicode.Katakana, r) && r != 'ー' {
			return false
		}
	}
	return true
}

// readingOverrides maps an uninflected surface plus the reading UniDic gives it
// to the reading lyrics almost always mean. UniDic lists only the formal or
// literary reading for these words (私 = ワタクシ, 明日 = アス). The override
// applies only when UniDic returns exactly that reading.
var readingOverrides = map[string]struct{ from, to string }{
	"私":  {"ワタクシ", "ワタシ"},
	"明日": {"アス", "アシタ"},
	"貴女": {"キジョ", "アナタ"},
}

// readingOf returns the Katakana/Hiragana reading of the surface form.
//   - all-Kana surfaces are read as written;
//   - uninflected words use LForm (先生 → センセイ, keeps エイ/オウ spelling);
//   - inflected words rebuild the reading from the lemma reading:
//     行っ (lemma 行く, LForm イク) → イ + ッ → イッ;
//   - otherwise fall back to Pron (来 → キ), then LForm.
func readingOf(surface string, f []string) string {
	if allKana(surface) {
		return surface
	}
	lform := feature(f, featLForm)
	pron := feature(f, featPron)
	if cf := feature(f, featConjForm); !valid(cf) {
		if o, ok := readingOverrides[surface]; ok && lform == o.from {
			return o.to
		}
		if valid(lform) {
			return lform
		}
		if valid(pron) {
			return pron
		}
		return ""
	}
	lemma := feature(f, featLemma)
	sStem, sOkuri := splitOkurigana(surface)
	lStem, lOkuri := splitOkurigana(lemma)
	if valid(lform) && sOkuri != "" && sStem == lStem {
		kl, ko := toKatakana(lform), toKatakana(lOkuri)
		if strings.HasSuffix(kl, ko) {
			return strings.TrimSuffix(kl, ko) + toKatakana(sOkuri)
		}
	}
	if valid(pron) {
		return pron
	}
	if valid(lform) {
		return lform
	}
	return ""
}
