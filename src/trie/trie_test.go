/** This test file was generated with the help of an AI tool (Claude) */

package trie

import "testing"

// TestGetLongest: Checks which stored value is returned for different names
func TestGetLongest(t *testing.T) {
	root := New[int]()
	root.Insert("b", 1)
	root.Insert("a.b", 2)
	root.Insert("d.c", 3)

	tests := []struct {
		name      string
		query     string
		wantValue int
		wantFound bool
	}{
		{"exact short", "b", 1, true},
		{"exact long", "a.b", 2, true},
		{"below short", "x.b", 1, true},
		{"below long", "x.a.b", 2, true},
		{"deep below long", "z.y.x.a.b", 2, true},
		{"exact other tree", "d.c", 3, true},
		{"below other tree", "x.d.c", 3, true},
		{"label boundary", "xd.c", 0, false},
		{"label boundary short", "xb", 0, false},
		{"parent of stored", "c", 0, false},
		{"unrelated", "e", 0, false},
		{"unrelated long", "x.e", 0, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, found := root.GetLongest(test.query)
			if found != test.wantFound || value != test.wantValue {
				t.Errorf(
					"GetLongest(%q) = (%d, %v), want (%d, %v)",
					test.query,
					value,
					found,
					test.wantValue,
					test.wantFound,
				)
			}
		})
	}
}

// TestGetLongestEmptyTrie: Checks nothing is found in trie without inserts
func TestGetLongestEmptyTrie(t *testing.T) {
	root := New[int]()

	_, found := root.GetLongest("a.b")
	if found {
		t.Errorf("found something in empty trie")
	}
}

// TestInsertOverwrite: Checks inserting same name again replaces its value
func TestInsertOverwrite(t *testing.T) {
	root := New[string]()
	root.Insert("a.b", "first")
	root.Insert("a.b", "second")

	value, found := root.GetLongest("a.b")
	if !found || value != "second" {
		t.Errorf("GetLongest = (%q, %v), want (\"second\", true)", value, found)
	}
}

// TestInsertKeepsParent: Checks inserting child does not remove parent value
func TestInsertKeepsParent(t *testing.T) {
	root := New[int]()
	root.Insert("b", 1)
	root.Insert("c.a.b", 2)

	value, found := root.GetLongest("a.b")
	if !found || value != 1 {
		t.Errorf("GetLongest(a.b) = (%d, %v), want (1, true)", value, found)
	}
}

// TestZeroValueStored: Checks stored zero value is still reported as found
func TestZeroValueStored(t *testing.T) {
	root := New[struct{}]()
	root.Insert("a.b", struct{}{})

	_, found := root.GetLongest("a.b")
	if !found {
		t.Errorf("stored empty value not found")
	}
}
