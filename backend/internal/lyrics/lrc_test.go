package lyrics

import (
	"reflect"
	"testing"
)

func TestParseLRC(t *testing.T) {
	in := "[ar:YOASOBI]\n[ti:アイドル]\n[al:アイドル]\n[length:03:33]\n" +
		"[00:12.50]無敵の笑顔で\n" +
		"[00:05.123]three digits\n" +
		"[00:20]no fraction\n" +
		"[00:30.00][01:30.00]chorus\n" +
		"[00:40.00]\n" +
		"[00:41.00]<00:41.00>word <00:41.50>level\n" +
		"not a lyric line\n"
	got := ParseLRC(in)
	want := []RawLine{
		{5123, "three digits"},
		{12500, "無敵の笑顔で"},
		{20000, "no fraction"},
		{30000, "chorus"},
		{40000, ""},
		{41000, "word level"},
		{90000, "chorus"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestParseLRCOffset(t *testing.T) {
	got := ParseLRC("[offset:+500]\n[00:10.00]a\n[00:00.20]b\r\n")
	want := []RawLine{{0, "b"}, {9500, "a"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	got = ParseLRC("[offset:-250]\n[00:10.00]a")
	if got[0].TimestampMs != 10250 {
		t.Errorf("negative offset: got %d", got[0].TimestampMs)
	}
}

func TestParsePlain(t *testing.T) {
	got := ParsePlain("\n\nline 1\r\nline 2\n\nline 3\n\n")
	want := []string{"line 1", "line 2", "", "line 3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
