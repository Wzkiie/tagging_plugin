package match

import (
	"regexp"
	"strings"
)

// albumSuffix: Ausgaben-Zusatz am Ende eines Albumtitels ("(EP)", "[Deluxe Version]", " - Single", " EP").
// Live, Remix, Acoustic usw. gehören bewusst nicht dazu: das sind andere Veröffentlichungen.
var albumSuffix = regexp.MustCompile(`(?i)\s*(?:[(\[][^()\[\]]*\b(?:ep|single|deluxe|remaster(?:ed)?|edition|bonus|expanded|anniversary|international|explicit)\b[^()\[\]]*[)\]]|\s-\s(?:ep|single)|\s(?:ep))\s*$`)

func albumBase(s string) string {
	for {
		t := albumSuffix.ReplaceAllString(s, "")
		if t == s || strings.TrimSpace(t) == "" {
			return s
		}
		s = t
	}
}

// SameAlbum: passt das Cover des Deezer-Albums zum Album im Tag?
func SameAlbum(tag, deezer string) bool {
	if Norm(tag) == "" || Norm(deezer) == "" { // Titel nur aus Zeichen ("+", "÷")
		return strings.EqualFold(strings.TrimSpace(tag), strings.TrimSpace(deezer))
	}
	if Ratio(tag, deezer) >= 0.9 {
		return true
	}
	a, b := albumBase(tag), albumBase(deezer)
	return Norm(a) == Norm(b) && sameFlags(versionFlags(tag), versionFlags(deezer))
}
