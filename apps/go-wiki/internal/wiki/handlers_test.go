package wiki

import "testing"

func TestValidTitle(t *testing.T) {
	for _, title := range []string{"FrontPage", "Page1", "ABC123"} {
		if !ValidTitle.MatchString(title) {
			t.Fatalf("expected valid: %s", title)
		}
	}
	for _, title := range []string{"", "bad-name", "../etc", "space here"} {
		if ValidTitle.MatchString(title) {
			t.Fatalf("expected invalid: %q", title)
		}
	}
}
