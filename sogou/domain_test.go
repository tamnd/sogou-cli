package sogou

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring (mint, resolve), which need no network. The client's
// HTTP behaviour is covered in the *_test.go files.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "sogou" {
		t.Errorf("Scheme = %q, want sogou", info.Scheme)
	}
	if len(info.Hosts) == 0 {
		t.Errorf("Hosts = %v, want at least one host", info.Hosts)
	}
	if info.Identity.Binary != "sogou" {
		t.Errorf("Identity.Binary = %q, want sogou", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in  string
		typ string
		id  string
	}{
		{"golang tutorial", "search", "golang tutorial"},
		{"Go 语言", "search", "Go 语言"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("search", "golang")
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	want := WebBaseURL + "/web?query=golang"
	if got != want {
		t.Errorf("Locate = %q, want %q", got, want)
	}
}

func TestLocateUnknownType(t *testing.T) {
	_, err := Domain{}.Locate("unknown", "foo")
	if err == nil {
		t.Error("expected error for unknown resource type, got nil")
	}
}

// TestHostWiring mounts the driver in a kit Host and checks the round trip.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.ResolveOn("sogou", "golang")
	if err != nil {
		t.Fatalf("ResolveOn: %v", err)
	}
	if got.String() != "sogou://search/golang" {
		t.Errorf("ResolveOn = %q, want sogou://search/golang", got.String())
	}
}
