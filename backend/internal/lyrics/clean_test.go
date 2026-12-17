package lyrics

import "testing"

func TestCleanTitle(t *testing.T) {
	cases := map[string]string{
		"アイドル":                             "アイドル",
		"Yesterday - Remastered 2009":      "Yesterday",
		"紅蓮華 - TV Size":                    "紅蓮華",
		"Song (feat. Someone)":             "Song",
		"Song [Bonus Track]":               "Song",
		`Kataomoi - From "Some Movie"`:     "Kataomoi",
		"夜に駆ける (TV Size)":                  "夜に駆ける",
		"Title (2019 ver.)":                "Title",
		"Song - Live at Budokan":           "Song",
		"Hyphen-Name":                      "Hyphen-Name",
		"Re:Re: - 2016 Remaster":           "Re:Re:",
		"Night Dancer (with Someone Else)": "Night Dancer",
	}
	for in, want := range cases {
		if got := CleanTitle(in); got != want {
			t.Errorf("CleanTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPrimaryArtist(t *testing.T) {
	cases := map[string]string{
		"YOASOBI":            "YOASOBI",
		"Ado, Vaundy":        "Ado",
		"米津玄師 & Someone":     "米津玄師",
		"Artist feat. Other": "Artist",
		"アーティスト、別の人":         "アーティスト",
		"A × B":              "A",
	}
	for in, want := range cases {
		if got := PrimaryArtist(in); got != want {
			t.Errorf("PrimaryArtist(%q) = %q, want %q", in, got, want)
		}
	}
}
