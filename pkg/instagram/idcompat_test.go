package instagram

import (
	"regexp"
	"strings"
	"testing"
)

func TestPublicMessageIDCompatibility(t *testing.T) {
	legacy := regexp.MustCompile(`^[A-Za-z0-9_:.\-]{1,191}$`)
	raw := "mid.$cAEAY8m5CvDeozz-6jAx5y4aQQd_a"
	public := PublicMessageID(raw)
	if !strings.HasPrefix(public, "mid.") || !legacy.MatchString(public) || len(public) > 191 {
		t.Fatal(public)
	}
	if public == raw || !strings.Contains(raw, "$") {
		t.Fatal(public)
	}
	if back := CanonicalMessageID(public); back != raw {
		t.Fatal(back, raw)
	}
	if again := PublicMessageID(public); again != public {
		t.Fatal("public ID is not stable", again)
	}
	for _, safe := range []string{"mid.123", "fixture-inbound", "mid.test_abc-1:2.3"} {
		if PublicMessageID(safe) != safe || CanonicalMessageID(safe) != safe {
			t.Fatal("already compatible ID changed", safe, PublicMessageID(safe))
		}
	}
	if CanonicalMessageID("mid.grt1.%%%") != "mid.grt1.%%%" {
		t.Fatal("malformed alias accepted")
	}
	long := "mid.$" + strings.Repeat("a", 131)
	if PublicMessageID(long) != long {
		t.Fatal("oversized alias should not exceed legacy limit")
	}
}
