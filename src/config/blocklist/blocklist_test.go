/** This test file was generated with the help of an AI tool (Claude) */

package blocklist

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/trie"
)

// loadContent: Loads blocklist with `content` and empty zones
func loadContent(t *testing.T, content string) (*trie.Node[struct{}], error) {
	path := filepath.Join(t.TempDir(), "list")
	err := os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return Load([]string{path}, trie.New[zone.Zone]())
}

// TestLoadBlocked: Checks which names end up blocked and which are ignored
func TestLoadBlocked(t *testing.T) {
	content := strings.Join([]string{
		"# comment only",
		"",
		"   ",
		"plain.example.com",
		"  spaces.example.com   # trailing comment",
		"UPPER.Example.COM",
		"dot.example.com.",
		"crlf.example.com\r",
		"0.0.0.0 hosts1.example.com hosts2.example.com",
		":: v6.example.com",
		"fe80::1 v6b.example.com",
		"under_score-1.example.com",
		"127.0.0.1 localhost",
		"1.2.3.4",
		"localhost",
		"localhost.localdomain",
		"local",
		"broadcasthost",
		"ip6-localhost ip6-loopback ip6-localnet ip6-mcastprefix",
		"ip6-allnodes ip6-allrouters ip6-allhosts",
	}, "\n")

	blocked, err := loadContent(t, content)
	if err != nil {
		t.Fatal(err)
	}

	mustBlock := []string{
		"plain.example.com",
		"spaces.example.com",
		"upper.example.com",
		"dot.example.com",
		"crlf.example.com",
		"hosts1.example.com",
		"hosts2.example.com",
		"v6.example.com",
		"v6b.example.com",
		"under_score-1.example.com",
		"sub.plain.example.com",
	}
	for _, name := range mustBlock {
		if _, found := blocked.GetLongest(name); !found {
			t.Errorf("%s should be blocked", name)
		}
	}

	mustNotBlock := []string{
		"bplain.example.com",
		"example.com",
		"localhost",
		"localhost.localdomain",
		"local",
		"broadcasthost",
		"ip6-localhost",
		"ip6-loopback",
		"ip6-localnet",
		"ip6-mcastprefix",
		"ip6-allnodes",
		"ip6-allrouters",
		"ip6-allhosts",
		"0.0.0.0",
		"1.2.3.4",
		"127.0.0.1",
		"::",
		"fe80::1",
	}
	for _, name := range mustNotBlock {
		if _, found := blocked.GetLongest(name); found {
			t.Errorf("%s should not be blocked", name)
		}
	}
}

// TestLoadMoreFiles: Checks names from all files are merged
func TestLoadMoreFiles(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "second")
	os.WriteFile(first, []byte("one.example.com\n"), 0o644)
	os.WriteFile(second, []byte("two.example.com\n"), 0o644)

	blocked, err := Load([]string{first, second}, trie.New[zone.Zone]())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.example.com", "two.example.com"} {
		if _, found := blocked.GetLongest(name); !found {
			t.Errorf("%s should be blocked", name)
		}
	}
}

// TestLoadSkipsZoneNames: Checks names inside loaded zone are not blocked
func TestLoadSkipsZoneNames(t *testing.T) {
	zones := trie.New[zone.Zone]()
	zones.Insert("home.lan", zone.Zone{Apex: "home.lan"})

	path := filepath.Join(t.TempDir(), "list")
	os.WriteFile(path, []byte("nas.home.lan\nads.example.com\n"), 0o644)

	blocked, err := Load([]string{path}, zones)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := blocked.GetLongest("nas.home.lan"); found {
		t.Errorf("nas.home.lan is in zone, should not be blocked")
	}
	if _, found := blocked.GetLongest("ads.example.com"); !found {
		t.Errorf("ads.example.com should be blocked")
	}
}

// TestLoadErrors: Checks bad lines are start-up errors with `<file>:<line>:` prefix
func TestLoadErrors(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	label64 := strings.Repeat("a", 64)
	name253 := strings.Join([]string{label63, label63, label63, strings.Repeat("a", 61)}, ".")
	name254 := name253 + "a"

	tests := []struct {
		name    string
		content string
		wantOk  bool
		line    string
	}{
		{"label 63 ok", label63 + ".com", true, ""},
		{"name 253 ok", name253, true, ""},
		{"label 64", label64 + ".com", false, ":1:"},
		{"name 254", name254, false, ":1:"},
		{"empty label", "a..com", false, ":1:"},
		{"leading dot", ".example.com", false, ":1:"},
		{"bad char", "bad!name.com", false, ":1:"},
		{"url", "ok.com http://example.com", false, ":1:"},
		{"wildcard", "*.example.com", false, ":1:"},
		{"non ascii", "příklad.cz", false, ":1:"},
		{"bad on later line", "ok.com\n\n# c\nbad!.com", false, ":4:"},
		{"bad after hosts address", "0.0.0.0 ok.com bad!.com", false, ":1:"},
		{"ipv4 not first token", "ok.com 0.0.0.0", true, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := loadContent(t, test.content)
			if test.wantOk && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !test.wantOk {
				if err == nil {
					t.Fatalf("expected error")
				}
				if !strings.Contains(err.Error(), test.line) {
					t.Errorf("error %q should contain %q", err, test.line)
				}
			}
		})
	}
}

// TestLoadMissingFile: Checks unreadable file is error
func TestLoadMissingFile(t *testing.T) {
	_, err := Load([]string{"/nonexistent"}, trie.New[zone.Zone]())
	if err == nil {
		t.Errorf("expected error")
	}
}
