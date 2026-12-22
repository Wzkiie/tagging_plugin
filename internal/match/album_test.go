package match

import "testing"

func TestSameAlbum(t *testing.T) {
	for _, c := range []struct {
		tag, deezer string
		want        bool
	}{
		{"Dewlit Veil", "Dewlit Veil (EP)", true},
		{"Lungs (Deluxe Version)", "Lungs (International Version)", true},
		{"Nevermind", "Nevermind (Remastered 2011)", true},
		{"Foo - Single", "Foo", true},
		{"+", "+", true},
		{"Kamikaze", "Reloaded", false},
		{"LITYWAY VOL. 1", "GEISTERHAUS", false},
		{"orange", "so heiß (feat. CRO)", false},
		{"Dear You", "10 Letters", false},
		{"Greatest Hits", "Greatest Hits (Live)", false},
		{"Songs (Acoustic Version)", "Songs", false},
		{"+", "÷", false},
	} {
		if got := SameAlbum(c.tag, c.deezer); got != c.want {
			t.Errorf("SameAlbum(%q, %q) = %v", c.tag, c.deezer, got)
		}
	}
}
