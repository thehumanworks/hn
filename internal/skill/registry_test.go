package skill

import "testing"

func TestList(t *testing.T) {
	metas, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(metas) < 5 {
		t.Fatalf("expected at least 5 skills, got %d", len(metas))
	}
	names := map[string]bool{}
	for _, m := range metas {
		if m.Name == "" || m.Summary == "" {
			t.Fatalf("empty meta: %+v", m)
		}
		names[m.Name] = true
	}
	for _, want := range []string{"hackernews-cli", "hn-show", "hn-search", "hn-filter"} {
		if !names[want] {
			t.Fatalf("missing skill %q", want)
		}
	}
}

func TestGet(t *testing.T) {
	data, err := Get("hn-show")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 100 {
		t.Fatalf("skill too short")
	}
}

func TestGetMissing(t *testing.T) {
	_, err := Get("no-such-skill")
	if err == nil {
		t.Fatal("expected error")
	}
}
