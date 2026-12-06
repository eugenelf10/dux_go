package duxgo

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/eugenelf10/dux_go/path"
)

type paramPair struct {
	key   string
	value string
}

func insertOK(t *testing.T, root *node[string], p, value string) {
	t.Helper()
	if _, err := root.insert(path.New(p), value, true); err != nil {
		t.Fatalf("insert %q: %v", p, err)
	}
}

func insertNoValue(t *testing.T, root *node[string], p string) {
	t.Helper()
	if _, err := root.insert(path.New(p), "", false); err != nil {
		t.Fatalf("insert %q without value: %v", p, err)
	}
}

func buildTree(t *testing.T, pairs [][2]string) *node[string] {
	t.Helper()
	root := &node[string]{}
	for _, kv := range pairs {
		insertOK(t, root, kv[0], kv[1])
	}
	return root
}

func matchValue(t *testing.T, root *node[string], p, want string) {
	t.Helper()
	got, _, ok := root.match(path.New(p), false)
	if !ok || got != want {
		t.Fatalf("match %q = (%q, %v), want (%q, true)", p, got, ok, want)
	}
}

func matchNone(t *testing.T, root *node[string], p string) {
	t.Helper()
	if got, _, ok := root.match(path.New(p), false); ok {
		t.Fatalf("match %q = (%q, true), want no match", p, got)
	}
}

func matchWithParams(t *testing.T, root *node[string], p, wantValue string, wantParams []paramPair) {
	t.Helper()
	got, params, ok := root.match(path.New(p), true)
	if !ok || got != wantValue {
		t.Fatalf("match %q = (%q, %v), want (%q, true)", p, got, ok, wantValue)
	}
	if len(params) != len(wantParams) {
		t.Fatalf("match %q params = %v, want %v", p, params, wantParams)
	}
	for i := range params {
		if params[i].Key() != wantParams[i].key || params[i].Value() != wantParams[i].value {
			t.Fatalf("match %q param %d = (%q, %q), want (%q, %q)",
				p, i, params[i].Key(), params[i].Value(), wantParams[i].key, wantParams[i].value)
		}
	}
}

func treeString(n *node[string]) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q/%d/%v/%v/%v/%d/%v:[", n.prefix.Buffer(), n.nodeType, n.hasValue, n.value, n.dynamicChild, n.priority, n.indices)
	for i := range n.children {
		b.WriteString(treeString(&n.children[i]))
	}
	b.WriteString("]")
	return b.String()
}

func TestInsert(t *testing.T) {
	t.Run("into root", func(t *testing.T) {
		root := &node[string]{}
		if !root.isValidTree() {
			t.Fatal("empty tree invalid")
		}
		insertOK(t, root, "/hello/world", "1")
		if !root.hasValue || root.value != "1" || len(root.children) != 0 || len(root.indices) != 0 ||
			root.dynamicChild || root.prefix.Buffer() != "/hello/world" {
			t.Fatalf("unexpected root: %s", treeString(root))
		}
		if !root.isValidTree() {
			t.Fatal("tree invalid after insert into root")
		}
	})

	t.Run("mixed routes", func(t *testing.T) {
		root := &node[string]{}
		paths := []string{
			"{dyn}/foo/bar",
			"{dyn}/foother",
			"{dyn}/foo/bazz",
			"{dyn}/foo/ba",
			"/foo/{param}/bar",
			"/foo/{param}/bazz",
			"/foo/{param}",
			"other/long/path",
			"other/long",
			"other/longappend",
		}
		values := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
		for i, p := range paths {
			insertOK(t, root, p, values[i])
		}
		queries := []string{
			"param/foo/bar",
			"otherparam/foother",
			"anotherparam/foo/bazz",
			"12345/foo/ba",
			"/foo/{param}/bar",
			"/foo/{param}/bazz",
			"/foo/{param}",
			"other/long/path",
			"other/long",
			"other/longappend",
		}
		for i, p := range queries {
			matchValue(t, root, p, values[i])
		}
		if !root.isValidTree() {
			t.Fatal("tree invalid after mixed inserts")
		}
	})

	t.Run("leading param with literal sibling and empty route", func(t *testing.T) {
		root := &node[string]{}
		insertOK(t, root, "{de}", "512")
		insertOK(t, root, "/other", "11")
		insertOK(t, root, "", "22")
		if !root.isValidTree() {
			t.Fatal("tree invalid")
		}
		matchWithParams(t, root, "anything", "512", []paramPair{{"de", "anything"}})
		matchWithParams(t, root, "", "22", nil)
		matchValue(t, root, "/other", "11")
		matchNone(t, root, "/anything")
	})

	t.Run("empty literal after param route", func(t *testing.T) {
		root := &node[string]{}
		insertOK(t, root, "{de}", "512")
		insertNoValue(t, root, "")
		insertOK(t, root, "", "22")
		if !root.isValidTree() {
			t.Fatal("tree invalid")
		}
		matchWithParams(t, root, "anything", "512", []paramPair{{"de", "anything"}})
		matchWithParams(t, root, "", "22", nil)
	})

	t.Run("empty path before or after leading param", func(t *testing.T) {
		a := &node[string]{}
		insertOK(t, a, "{de}", "512")
		insertOK(t, a, "", "22")

		b := &node[string]{}
		insertOK(t, b, "", "22")
		insertOK(t, b, "{de}", "512")

		if !a.eqlTreeExact(b) {
			t.Fatal("trees differ")
		}
	})

	t.Run("wildcard twice", func(t *testing.T) {
		root := &node[string]{}
		insertOK(t, root, "{*wild}", "15")
		if _, err := root.insert(path.New("{*wild}"), "62", true); !errors.Is(err, ErrPathAlreadyExists) {
			t.Fatalf("second wildcard insert: got %v, want ErrPathAlreadyExists", err)
		}
	})
}

func TestInsertErrors(t *testing.T) {
	root := buildTree(t, [][2]string{
		{"/foo/{param}/bar", "1"},
		{"/foo/{param}/bazz", "2"},
		{"/other/", "3"},
		{"/bar/{*wild}", "3"},
	})

	cases := []struct {
		path string
		want error
	}{
		{"/foo/{param}/bar", ErrPathAlreadyExists},
		{"/foo/{param}/bazz", ErrPathAlreadyExists},
		{"/foo/{other}/bazz", ErrConflictingDynamic},
		{"/foo/{other}/", ErrConflictingDynamic},
		{"/other/{other", path.ErrUnclosedParam},
		{"/other/other}", path.ErrUnexpectedClosingBrace},
		{"/other/{*wild", path.ErrUnclosedParam},
		{"/other/*wild}", path.ErrUnexpectedClosingBrace},
		{"/other/{}/bar", path.ErrEmptyParam},
		{"/other/{*}/bazz", path.ErrEmptyWildcardParam},
		{"/other/pref{param}/bazz", ErrFoundPrefix},
		{"/other/{param}suf/bazz", ErrFoundSuffix},
		{"/other/{/param}/bazz", path.ErrIllegalCharacter},
		{"/other/{par*am}/bazz", path.ErrIllegalCharacter},
		{"/other/{param}{otherparam}/bazz", ErrInvalidNodeSequence},
		{"/other/{*wild}/bazz", ErrNonExhaustingWildcard},
		{"/bar/{*wild}/bazz", ErrNonExhaustingWildcard},
	}

	prior := [][2]string{
		{"/foo/{param}/bar", "1"},
		{"/foo/{param}/bazz", "2"},
		{"/other/", "3"},
		{"/bar/{*wild}", "3"},
	}

	for _, c := range cases {
		if _, err := root.insert(path.New(c.path), "x", true); !errors.Is(err, c.want) {
			t.Errorf("insert %q: got %v, want %v", c.path, err, c.want)
		}
		if !root.isValidTree() {
			t.Errorf("tree invalid after failed insert %q", c.path)
		}
		for _, kv := range prior {
			matchValue(t, root, kv[0], kv[1])
		}
	}

	t.Run("empty root rollback", func(t *testing.T) {
		r := &node[string]{}
		_, err := r.insert(path.New("/other/{param}{otherparam}/bazz"), "x", true)
		if !errors.Is(err, ErrInvalidNodeSequence) {
			t.Fatalf("got %v, want ErrInvalidNodeSequence", err)
		}
		if !r.isValidTree() || r.hasValue || r.prefix.Buffer() != "" || len(r.children) != 0 {
			t.Fatalf("root not rolled back: %s", treeString(r))
		}
	})
}

func TestInsertFrom(t *testing.T) {
	t.Run("no matching children", func(t *testing.T) {
		r1 := buildTree(t, [][2]string{{"/foo/bar/bazz", "1"}})
		n, err := r1.insert(path.New("/foo/bar/"), "", false)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = n.insertFrom(path.New("1"), "2", true); err != nil {
			t.Fatal(err)
		}
		r1.priority++
		if _, err = n.insertFrom(path.New("{dyn}"), "3", true); err != nil {
			t.Fatal(err)
		}
		r1.priority++

		r2 := buildTree(t, [][2]string{
			{"/foo/bar/bazz", "1"},
			{"/foo/bar/1", "2"},
			{"/foo/bar/{dyn}", "3"},
		})
		if !r1.eqlTreeExact(r2) {
			t.Fatalf("trees differ:\n%s\n%s", treeString(r1), treeString(r2))
		}
	})

	t.Run("with matching children", func(t *testing.T) {
		r1 := buildTree(t, [][2]string{{"/foo/bar/bazz", "1"}})
		n, err := r1.insert(path.New("/foo/bar/"), "", false)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = n.insertFrom(path.New("bad"), "2", true); err != nil {
			t.Fatal(err)
		}
		r1.priority++
		if _, err = n.insertFrom(path.New("baloon"), "3", true); err != nil {
			t.Fatal(err)
		}
		r1.priority++
		if !n.compress() {
			t.Fatal("compress failed")
		}

		r2 := buildTree(t, [][2]string{
			{"/foo/bar/bazz", "1"},
			{"/foo/bar/bad", "2"},
			{"/foo/bar/baloon", "3"},
		})
		if !r1.eqlTreeExact(r2) {
			t.Fatalf("trees differ:\n%s\n%s", treeString(r1), treeString(r2))
		}
	})
}

func TestMatch(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		root := buildTree(t, [][2]string{{"/foo/bazz", "1"}})
		matchValue(t, root, "/foo/bazz", "1")
		matchNone(t, root, "/foo/bazz/1")

		insertOK(t, root, "/foo/{dyn}", "2")
		matchValue(t, root, "/foo/bazz", "1")
		matchNone(t, root, "/foo/bazz/1")
		matchValue(t, root, "/foo/other", "2")
	})

	t.Run("wild param is normalized", func(t *testing.T) {
		root := buildTree(t, [][2]string{{"/foo/{*wild}", "1"}})
		matchWithParams(t, root, "/foo/anything", "1", []paramPair{{"wild", "anything"}})
	})

	t.Run("empty param", func(t *testing.T) {
		root := buildTree(t, [][2]string{
			{"/{p}/bazz", "1"},
			{"/{p}/bar", "2"},
			{"/{p}/", "3"},
		})
		matchValue(t, root, "//bazz", "1")
		matchValue(t, root, "//bar", "2")
		matchValue(t, root, "//", "3")
		matchNone(t, root, "/")

		insertOK(t, root, "/{p}", "15")
		matchValue(t, root, "/", "15")
		insertOK(t, root, "/", "16")
		matchValue(t, root, "/", "16")
	})

	t.Run("last empty param", func(t *testing.T) {
		root := buildTree(t, [][2]string{
			{"/foo/bazz", "1"},
			{"/foo/bar", "2"},
			{"/foo/{param}", "3"},
		})
		matchValue(t, root, "/foo/", "3")
		insertOK(t, root, "/foo/", "4")
		matchValue(t, root, "/foo/", "4")
	})
}

func TestRemovePath(t *testing.T) {
	t.Run("mixed routes", func(t *testing.T) {
		root := buildTree(t, [][2]string{
			{"/foo/bar", "5"},
			{"/foo/bazz", "1"},
			{"2/3", "2"},
		})
		if !root.isValidTree() {
			t.Fatal("tree invalid before removals")
		}
		root.removePathAndCompress(path.New("/foo/bar"))
		if !root.isValidTree() {
			t.Fatal("tree invalid after first removal")
		}
		root.removePathAndCompress(path.New("2/3"))
		for _, p := range []string{"/foo/bazz/{dyn}", "/foo/bazz/{dyn}/1", "/foo/bazz/{dyn}/2"} {
			insertOK(t, root, p, p)
		}
		root.removePathAndCompress(path.New("/foo/bazz/{dyn}/2"))
		if !root.isValidTree() {
			t.Fatal("tree invalid after final removal")
		}
	})

	t.Run("from root", func(t *testing.T) {
		root := buildTree(t, [][2]string{
			{"/foo/{dyn}/bar", "1"},
			{"/foo/{dyn}", "2"},
		})
		root.removePathAndCompress(path.New("/foo/{dyn}/bar"))
		if len(root.children) != 1 || len(root.indices) != 0 || !root.dynamicChild || root.prefix.Buffer() != "/foo/" {
			t.Fatalf("unexpected root: %s", treeString(root))
		}
		child := &root.children[0]
		if child.prefix.Buffer() != "{dyn}" || !child.hasValue || child.value != "2" ||
			len(child.children) != 0 || len(child.indices) != 0 || child.dynamicChild {
			t.Fatalf("unexpected child: %s", treeString(child))
		}
		if !root.isValidTree() {
			t.Fatal("tree invalid")
		}

		root2 := buildTree(t, [][2]string{{"foo/", "1"}, {"{dyn}", "2"}})
		root2.removePathAndCompress(path.New("{dyn}"))
		if !root2.hasValue || root2.value != "1" || len(root2.children) != 0 || len(root2.indices) != 0 ||
			root2.dynamicChild || root2.prefix.Buffer() != "foo/" {
			t.Fatalf("unexpected root2: %s", treeString(root2))
		}
	})

	t.Run("non existing route", func(t *testing.T) {
		root := buildTree(t, [][2]string{
			{"/foo/bar/bazz", "1"},
			{"/foo/bar/{dyn}", "2"},
		})
		before := treeString(root)
		for _, p := range []string{"/foo/bar/ba", "/foo/bar/", "/foo", "/foo/bar/{othername}"} {
			if removed := root.removePathAndCompress(path.New(p)); removed {
				t.Errorf("removePath(%q) reported removed", p)
			}
		}
		if got := treeString(root); got != before {
			t.Fatalf("tree changed:\nbefore: %s\nafter:  %s", before, got)
		}
	})
}

func TestAddChild(t *testing.T) {
	n1 := buildTree(t, [][2]string{{"/", "15"}})

	add := func(p, value string) {
		t.Helper()
		child, err := createNode(path.New(p), value, true)
		if err != nil {
			t.Fatal(err)
		}
		n1.addChild(child)
	}

	add("bar", "48")
	if len(n1.children) != 1 || n1.dynamicChild {
		t.Fatalf("unexpected children after static child: %s", treeString(n1))
	}

	add("{*wild}", "55")
	if len(n1.children) != 2 || !n1.dynamicChild {
		t.Fatalf("unexpected children after dynamic child: %s", treeString(n1))
	}

	add("bazz", "66")
	if len(n1.children) != 3 || !n1.dynamicChild {
		t.Fatalf("unexpected children after third child: %s", treeString(n1))
	}

	if !n1.hasValue || n1.value != "15" {
		t.Fatalf("root value changed: %s", treeString(n1))
	}
	if !n1.children[0].isDynamic() || !n1.children[0].hasValue || n1.children[0].value != "55" {
		t.Fatalf("dynamic child wrong: %s", treeString(&n1.children[0]))
	}
	if !n1.children[1].hasValue || n1.children[1].value != "48" {
		t.Fatalf("first static child wrong: %s", treeString(&n1.children[1]))
	}
	if !n1.children[2].hasValue || n1.children[2].value != "66" {
		t.Fatalf("second static child wrong: %s", treeString(&n1.children[2]))
	}
}

func childIndexOf(parent, child *node[string]) int {
	for i := range parent.children {
		if &parent.children[i] == child {
			return i
		}
	}
	return -1
}

func checkChildOrder(t *testing.T, root *node[string], paths []string) {
	t.Helper()
	for i, p := range paths {
		n := root.findNode(path.New(p))
		if n == nil {
			t.Fatalf("findNode(%q) = nil", p)
		}
		if got := childIndexOf(root, n); got != i {
			t.Fatalf("%q at index %d, want %d", p, got, i)
		}
	}
}

func TestUpdateChildPriority(t *testing.T) {
	root := buildTree(t, [][2]string{
		{"/foo", "1"},
		{"/abc", "2"},
		{"/def", "3"},
		{"/{*wild}", "4"},
	})

	bump := func(p string, delta int32) {
		t.Helper()
		n := root.findNode(path.New(p))
		if n == nil {
			t.Fatalf("findNode(%q) = nil", p)
		}
		root.updateChildPriority(childIndexOf(root, n), delta)
	}

	checkChildOrder(t, root, []string{"/{*wild}", "/foo", "/abc", "/def"})
	bump("/def", 1)
	checkChildOrder(t, root, []string{"/{*wild}", "/def", "/foo", "/abc"})
	bump("/abc", 1)
	checkChildOrder(t, root, []string{"/{*wild}", "/def", "/abc", "/foo"})
	bump("/foo", 2)
	checkChildOrder(t, root, []string{"/{*wild}", "/foo", "/def", "/abc"})
}

func TestEqlTreeExact(t *testing.T) {
	r1 := &node[string]{}
	r2 := &node[string]{}
	if !r1.eqlTreeExact(r2) {
		t.Fatal("empty trees differ")
	}

	insertOK(t, r1, "/foo", "1")
	insertOK(t, r2, "/foo", "1")
	if !r1.eqlTreeExact(r2) {
		t.Fatal("trees with same route differ")
	}

	insertOK(t, r1, "/bar", "2")
	insertOK(t, r2, "/bar", "2")
	if !r1.eqlTreeExact(r2) {
		t.Fatal("trees with same routes differ")
	}

	insertOK(t, r2, "/{param}", "3")
	if r1.eqlTreeExact(r2) {
		t.Fatal("trees with different routes equal")
	}
}
