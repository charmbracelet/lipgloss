package tree_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
	"charm.land/lipgloss/v2/table"
	"charm.land/lipgloss/v2/tree"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
)

func TestTree(t *testing.T) {
	tr := tree.New().
		Child(
			"Foo",
			tree.Root("Bar").
				Child(
					"Qux",
					tree.Root("Quux").
						Child(
							"Foo",
							"Bar",
						),
					"Quuux",
				),
			"Baz",
		)

	t.Run("before", func(t *testing.T) {
		golden.RequireEqual(t, []byte(tr.String()))
	})

	tr.Enumerator(tree.RoundedEnumerator)

	t.Run("after", func(t *testing.T) {
		golden.RequireEqual(t, []byte(tr.String()))
	})
}

func TestTreeHidden(t *testing.T) {
	tree := tree.New().
		Child(
			"Foo",
			tree.Root("Bar").
				Child(
					"Qux",
					tree.Root("Quux").
						Child("Foo", "Bar").
						Hide(true),
					"Quuux",
				),
			"Baz",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeAllHidden(t *testing.T) {
	tree := tree.New().
		Child(
			"Foo",
			tree.Root("Bar").
				Child(
					"Qux",
					tree.Root("Quux").
						Child(
							"Foo",
							"Bar",
						),
					"Quuux",
				),
			"Baz",
		).Hide(true)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeRoot(t *testing.T) {
	tree := tree.New().
		Root("Root").
		Child(
			"Foo",
			tree.Root("Bar").
				Child("Qux", "Quuux"),
			"Baz",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeStartsWithSubtree(t *testing.T) {
	tree := tree.New().
		Child(
			tree.New().
				Root("Bar").
				Child("Qux", "Quuux"),
			"Baz",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeAddTwoSubTreesWithoutName(t *testing.T) {
	tree := tree.New().
		Child(
			"Bar",
			"Foo",
			tree.New().
				Child(
					"Qux",
					"Qux",
					"Qux",
					"Qux",
					"Qux",
				),
			tree.New().
				Child(
					"Quux",
					"Quux",
					"Quux",
					"Quux",
					"Quux",
				),
			"Baz",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeLastNodeIsSubTree(t *testing.T) {
	tree := tree.New().
		Child(
			"Foo",
			tree.Root("Bar").
				Child("Qux",
					tree.Root("Quux").Child("Foo", "Bar"),
					"Quuux",
				),
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeNil(t *testing.T) {
	tree := tree.New().
		Child(
			nil,
			tree.Root("Bar").
				Child(
					"Qux",
					tree.Root("Quux").
						Child("Bar"),
					"Quuux",
				),
			"Baz",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestNilValues(t *testing.T) {
	t.Run("new leaf", func(t *testing.T) {
		leaf := tree.NewLeaf(nil, false)
		if got := leaf.Value(); got != "" {
			t.Errorf("expected empty value, got %q", got)
		}
	})

	t.Run("set leaf value", func(t *testing.T) {
		leaf := tree.NewLeaf("value", false)
		leaf.SetValue(nil)
		if got := leaf.Value(); got != "" {
			t.Errorf("expected empty value, got %q", got)
		}
	})

	t.Run("new tree", func(t *testing.T) {
		tr := tree.Root(nil)
		if got := tr.Value(); got != "" {
			t.Errorf("expected empty value, got %q", got)
		}
	})

	t.Run("set tree value", func(t *testing.T) {
		tr := tree.Root("value")
		tr.SetValue(nil)
		if got := tr.Value(); got != "" {
			t.Errorf("expected empty value, got %q", got)
		}
	})
}

func TestTreeCustom(t *testing.T) {
	tree := tree.New().
		Child(
			"Foo",
			tree.New().
				Root("Bar").
				Child(
					"Qux",
					tree.New().
						Root("Quux").
						Child("Foo",
							"Bar",
						),
					"Quuux",
				),
			"Baz",
		).
		ItemStyle(lipgloss.NewStyle().
			Foreground(lipgloss.Color("9"))).
		EnumeratorStyle(lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")).
			PaddingRight(1)).
		IndenterStyle(lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")).
			PaddingRight(1)).
		Enumerator(func(tree.Children, int) string {
			return "->"
		}).
		Indenter(func(tree.Children, int) string {
			return "->"
		})

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeMultilineNode(t *testing.T) {
	tree := tree.New().
		Root("Big\nRoot\nNode").
		Child(
			"Foo",
			tree.New().
				Root("Bar").
				Child(
					"Line 1\nLine 2\nLine 3\nLine 4",
					tree.New().
						Root("Quux").
						Child(
							"Foo",
							"Bar",
						),
					"Quuux",
				),
			"Baz\nLine 2",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeSubTreeWithCustomEnumerator(t *testing.T) {
	tree := tree.New().
		Root("The Root Node™").
		Child(
			tree.New().
				Root("Parent").
				Child("child 1", "child 2").
				ItemStyleFunc(func(tree.Children, int) lipgloss.Style {
					return lipgloss.NewStyle().
						SetString("*")
				}).
				EnumeratorStyleFunc(func(_ tree.Children, i int) lipgloss.Style {
					return lipgloss.NewStyle().
						SetString("+").
						PaddingRight(1)
				}),
			"Baz",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeMixedEnumeratorSize(t *testing.T) {
	tree := tree.New().
		Root("The Root Node™").
		Child(
			"Foo",
			"Foo",
			"Foo",
			"Foo",
			"Foo",
		).Enumerator(func(_ tree.Children, i int) string {
		romans := map[int]string{
			1: "I",
			2: "II",
			3: "III",
			4: "IV",
			5: "V",
			6: "VI",
		}
		return romans[i+1]
	})

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeStyleNilFuncs(t *testing.T) {
	tree := tree.New().
		Root("Silly").
		Child("Willy ", "Nilly").
		ItemStyleFunc(nil).
		EnumeratorStyleFunc(nil)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeStyleAt(t *testing.T) {
	tree := tree.New().
		Root("Root").
		Child(
			"Foo",
			"Baz",
		).Enumerator(func(data tree.Children, i int) string {
		if data.At(i).Value() == "Foo" {
			return ">"
		}
		return "-"
	})

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestRootStyle(t *testing.T) {
	tree := tree.New().
		Root("Root").
		Child(
			"Foo",
			"Baz",
		).
		RootStyle(lipgloss.NewStyle().Background(lipgloss.Color("#5A56E0"))).
		ItemStyle(lipgloss.NewStyle().Background(lipgloss.Color("#04B575")))

	golden.RequireEqual(t, []byte(ansi.Strip(tree.String())))
}

func TestAt(t *testing.T) {
	data := tree.NewStringData("Foo", "Bar")

	if s := data.At(0).String(); s != "Foo" {
		t.Errorf("want 'Foo', got '%s'", s)
	}

	if n := data.At(10); n != nil {
		t.Errorf("want nil, got '%s'", n)
	}

	if n := data.At(-1); n != nil {
		t.Errorf("want nil, got '%s'", n)
	}
}

func TestFilterWithoutPredicate(t *testing.T) {
	data := tree.NewStringData("A", "B")
	filter := tree.NewFilter(data)
	check := func() {
		t.Helper()
		if got := filter.Length(); got != 2 {
			t.Errorf("want 2 items, got %d", got)
		}
		if got := filter.At(0); got != data.At(0) {
			t.Errorf("want A, got %v", got)
		}
	}

	check()
	filter.Filter(func(i int) bool { return i == 1 })
	if got := filter.Length(); got != 1 {
		t.Errorf("want 1 item, got %d", got)
	}
	filter.Filter(nil)
	check()
}

func TestFilter(t *testing.T) {
	data := tree.NewFilter(tree.NewStringData(
		"Foo",
		"Bar",
		"Baz",
		"Nope",
	)).
		Filter(func(index int) bool {
			return index != 3
		})

	tree := tree.New().
		Root("Root").
		Child(data)

	golden.RequireEqual(t, []byte(tree.String()))
	if got := data.At(1); got.Value() != "Bar" {
		t.Errorf("want Bar, got %v", got)
	}
	if got := data.At(10); got != nil {
		t.Errorf("want nil, got %v", got)
	}
}

func TestNodeDataRemoveOutOfBounds(t *testing.T) {
	data := tree.NewStringData("a")
	if l := data.Length(); l != 1 {
		t.Errorf("want data to contain 1 items, has %d", l)
	}
}

func TestTreeTable(t *testing.T) {
	tree := tree.New().
		Child(
			"Foo",
			tree.New().
				Root("Bar").
				Child(
					"Baz",
					"Baz",
					table.New().
						Width(20).
						StyleFunc(func(row, col int) lipgloss.Style {
							return lipgloss.NewStyle().Padding(0, 1)
						}).
						Headers("Foo", "Bar").
						Row("Qux", "Baz").
						Row("Qux", "Baz"),
					"Baz",
				),
			"Qux",
		)

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestAddItemWithAndWithoutRoot(t *testing.T) {
	t.Run("with root", func(t *testing.T) {
		t1 := tree.New().
			Child(
				"Foo",
				"Bar",
				tree.New().
					Child("Baz"),
				"Qux",
			)
		golden.RequireEqual(t, []byte(t1.String()))
	})

	t.Run("without root", func(t *testing.T) {
		t2 := tree.New().
			Child(
				"Foo",
				tree.New().
					Root("Bar").
					Child("Baz"),
				"Qux",
			)
		golden.RequireEqual(t, []byte(t2.String()))
	})
}

func TestEmbedListWithinTree(t *testing.T) {
	t1 := tree.New().
		Child(list.New("A", "B", "C").
			Enumerator(list.Arabic)).
		Child(list.New("1", "2", "3").
			Enumerator(list.Alphabet))

	golden.RequireEqual(t, []byte(t1.String()))
}

func TestMultilinePrefix(t *testing.T) {
	paddingsStyle := lipgloss.NewStyle().PaddingLeft(1).PaddingBottom(1)
	tree := tree.New().
		Enumerator(func(_ tree.Children, i int) string {
			if i == 1 {
				return "│\n│"
			}
			return " "
		}).
		Indenter(func(_ tree.Children, i int) string {
			return " "
		}).
		ItemStyle(paddingsStyle).
		Child("Foo Document\nThe Foo Files").
		Child("Bar Document\nThe Bar Files").
		Child("Baz Document\nThe Baz Files")

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestMultilinePrefixSubtree(t *testing.T) {
	paddingsStyle := lipgloss.NewStyle().
		Padding(0, 0, 1, 1)

	tree := tree.New().
		Child("Foo").
		Child("Bar").
		Child(
			tree.New().
				Root("Baz").
				Enumerator(func(_ tree.Children, i int) string {
					if i == 1 {
						return "│\n│"
					}
					return " "
				}).
				Indenter(func(tree.Children, int) string {
					return " "
				}).
				ItemStyle(paddingsStyle).
				Child("Foo Document\nThe Foo Files").
				Child("Bar Document\nThe Bar Files").
				Child("Baz Document\nThe Baz Files"),
		).
		Child("Qux")

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestMultilinePrefixInception(t *testing.T) {
	glowEnum := func(_ tree.Children, i int) string {
		if i == 1 {
			return "│\n│"
		}
		return " "
	}
	glowIndenter := func(_ tree.Children, i int) string {
		return "  "
	}
	paddingsStyle := lipgloss.NewStyle().PaddingLeft(1).PaddingBottom(1)
	tree := tree.New().
		Enumerator(glowEnum).
		Indenter(glowIndenter).
		ItemStyle(paddingsStyle).
		Child("Foo Document\nThe Foo Files").
		Child("Bar Document\nThe Bar Files").
		Child(
			tree.New().
				Enumerator(glowEnum).
				Indenter(glowIndenter).
				ItemStyle(paddingsStyle).
				Child("Qux Document\nThe Qux Files").
				Child("Quux Document\nThe Quux Files").
				Child("Quuux Document\nThe Quuux Files"),
		).
		Child("Baz Document\nThe Baz Files")

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTypes(t *testing.T) {
	tree := tree.New().
		Child(0).
		Child(true).
		Child([]any{"Foo", "Bar"}).
		Child([]string{"Qux", "Quux", "Quuux"})

	golden.RequireEqual(t, []byte(tree.String()))
}

func TestTreeOffsetAsymmetric(t *testing.T) {
	// Regression test for #535: Offset(start, end) treats start as "skip N from
	// the beginning" and end as "skip N from the end". The earlier
	// implementation swapped them when start > end, which made Offset(2, 1)
	// behave like Offset(1, 2) — the duckduckgoose example rendered only the
	// first two Ducks instead of the third Duck and the Goose.
	tr := tree.New().Child("Duck", "Duck", "Duck", "Goose", "Duck").Offset(2, 1)

	got := tr.String()
	wantHas := []string{"Duck", "Goose"}
	for _, w := range wantHas {
		if !strings.Contains(got, w) {
			t.Errorf("Offset(2,1) output should contain %q, got:\n%s", w, got)
		}
	}

	// The first two Ducks and the final Duck should be hidden.
	duckCount := strings.Count(got, "Duck")
	if duckCount != 1 {
		t.Errorf("Offset(2,1) should leave exactly one Duck visible (index 2), got %d:\n%s", duckCount, got)
	}
}

func TestTreeOffsetClampsNegative(t *testing.T) {
	// Offset(-5, -5) should be equivalent to Offset(0, 0): no skipping.
	tr := tree.New().Child("a", "b", "c").Offset(-5, -5)
	got := tr.String()
	for _, want := range []string{"a", "b", "c"} {
		if !strings.Contains(got, want) {
			t.Errorf("Offset(-5,-5) should still show %q, got:\n%s", want, got)
		}
	}
}

func TestTreeOffsetBeforeChild(t *testing.T) {
	tests := []struct {
		name string
		tree *tree.Tree
		want []string
	}{
		{
			name: "offset before children",
			tree: tree.New().Offset(1, 1).Child("a", "b", "c", "d"),
			want: []string{"b", "c"},
		},
		{
			name: "offset before adding more children",
			tree: tree.New().Child("a").Offset(2, 1).Child("b", "c", "d", "e"),
			want: []string{"c", "d"},
		},
		{
			name: "start offset exceeds length",
			tree: tree.New().Offset(10, 0).Child("a", "b"),
			want: nil,
		},
		{
			name: "end offset exceeds length",
			tree: tree.New().Offset(0, 10).Child("a", "b"),
			want: nil,
		},
		{
			name: "combined offsets exceed length",
			tree: tree.New().Offset(2, 2).Child("a", "b", "c"),
			want: nil,
		},
		{
			name: "max int start offset",
			tree: tree.New().Offset(math.MaxInt, 0).Child("a", "b"),
			want: nil,
		},
		{
			name: "max int end offset",
			tree: tree.New().Offset(0, math.MaxInt).Child("a", "b"),
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			children := tc.tree.Children()
			var got []string
			for i := range children.Length() {
				got = append(got, children.At(i).Value())
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Children() = %v, want %v", got, tc.want)
			}
		})
	}

	before := tree.New().Offset(1, 1).Child("a", "b", "c", "d").String()
	after := tree.New().Child("a", "b", "c", "d").Offset(1, 1).String()
	if before != after {
		t.Errorf("Offset before Child rendered:\n%s\nwant:\n%s", before, after)
	}
}

func TestTreeChildAfterSlice(t *testing.T) {
	tests := []struct {
		name     string
		children []any
		want     []string
	}{
		{"after []string", []any{"a", []string{"b", "c"}, "d"}, []string{"a", "b", "c", "d"}},
		{"after []any", []any{"a", []any{"b", "c"}, "d"}, []string{"a", "b", "c", "d"}},
		{"after []any with tree", []any{"a", []any{tree.Root("b"), "c"}, "d"}, []string{"a", "b", "c", "d"}},
		{"after other types", []any{"a", 0, "d"}, []string{"a", "0", "d"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			children := tree.Root("root").Child(tc.children...).Children()
			got := make([]string, 0, children.Length())
			for i := range children.Length() {
				got = append(got, children.At(i).Value())
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("want children %v, got %v", tc.want, got)
			}
		})
	}
}
