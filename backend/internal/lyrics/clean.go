package lyrics

import (
	"regexp"
	"strings"
)

var (
	bracketRe = regexp.MustCompile(`\s*\[[^\]]*\]`)
	featRe    = regexp.MustCompile(`(?i)\s*[(（](?:feat\.?|ft\.?|featuring|with)\s[^)）]*[)）]`)
	// Parenthesised version info: (TV Size), (Remastered 2011), (Live), (2019 ver.)
	versionParenRe = regexp.MustCompile(`(?i)\s*[(（][^)）]*(?:remaster|tv\s*size|tv\s*ver|tvサイズ|live|version|ver\.|edit|mix|mono|stereo|acoustic|instrumental|off vocal|anniversary)[^)）]*[)）]`)
	// " - Remastered 2011", " - TV Size", ` - From "Movie"`, " - Live", ...
	dashSuffixRe = regexp.MustCompile(`(?i)\s+[-–—]\s+.*(?:remaster|tv\s*size|tv\s*ver|tvサイズ|from\s|live|version|ver\.|edit|mix|mono|stereo|acoustic|instrumental|anniversary|bonus|deluxe|single|demo).*$`)
	spacesRe     = regexp.MustCompile(`\s+`)

	artistSplitRe = regexp.MustCompile(`(?i)\s*(?:,|、|&|×|\bfeat\.?\s|\bft\.?\s|\bfeaturing\s)\s*`)
)

// CleanTitle strips version/feature decorations from a track title so the
// LRCLIB search has a better chance of matching.
func CleanTitle(title string) string {
	t := title
	t = dashSuffixRe.ReplaceAllString(t, "")
	t = featRe.ReplaceAllString(t, "")
	t = versionParenRe.ReplaceAllString(t, "")
	t = bracketRe.ReplaceAllString(t, "")
	t = strings.TrimSpace(spacesRe.ReplaceAllString(t, " "))
	if t == "" {
		return strings.TrimSpace(title)
	}
	return t
}

// PrimaryArtist returns the first artist of a multi-artist string.
func PrimaryArtist(artist string) string {
	parts := artistSplitRe.Split(artist, 2)
	if p := strings.TrimSpace(parts[0]); p != "" {
		return p
	}
	return strings.TrimSpace(artist)
}
