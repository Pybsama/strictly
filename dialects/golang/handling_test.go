package golang_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/djurnel/strictly/dialects/golang"
	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

const cartPreamble = `
package shop

import (
	"slices"
	"sort"
)

type Item struct{ Price int }

type Cart struct {
	owner  string
	items  []Item
	prices map[string]int
}

type Order struct{ cart Cart }

var shared = &Cart{}
`

// handlingsOf inspects body as the content of a file that already declares Cart and Order,
// and renders each Handling of the named behavior as "KIND Root.path".
func handlingsOf(t *testing.T, behavior, body string) []string {
	t.Helper()
	art, err := golang.Inspect("shop.go", []byte(cartPreamble+body))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	var rendered []string
	for _, h := range findBehavior(t, art, behavior).Handlings {
		rendered = append(rendered, fmt.Sprintf("%s %s.%s", h.Kind, h.Subject.Root.Name, strings.Join(h.Subject.Path, ".")))
	}
	return rendered
}

func TestInspect_RecordsHandlingsOfFields(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "append to a receiver field is a mutation",
			body: `func (c *Cart) F(i Item) { c.items = append(c.items, i) }`,
			want: []string{"MUTATION Cart.items"},
		},
		{
			name: "element write, compound write and increment are mutations",
			body: `func (c *Cart) F() { c.prices["a"] = 1; c.prices["a"] += 2; c.prices["a"]++ }`,
			want: []string{"MUTATION Cart.prices", "MUTATION Cart.prices", "MUTATION Cart.prices"},
		},
		{
			name: "delete, clear and copy are mutations",
			body: `func (c *Cart) F(src []Item) { delete(c.prices, "a"); clear(c.items); copy(c.items, src) }`,
			want: []string{"MUTATION Cart.prices", "MUTATION Cart.items", "MUTATION Cart.items"},
		},
		{
			name: "reslicing the field onto itself is a mutation",
			body: `func (c *Cart) F() { c.items = c.items[1:] }`,
			want: []string{"MUTATION Cart.items"},
		},
		{
			name: "removal idiom reports the append",
			body: `func (c *Cart) F(i int) { c.items = append(c.items[:i], c.items[i+1:]...) }`,
			want: []string{"MUTATION Cart.items"},
		},
		{
			name: "range, range over len and counted loop are iterations",
			body: `func (c *Cart) F() {
				for range c.items {}
				for range len(c.items) {}
				for i := 0; i < len(c.items); i++ {}
			}`,
			want: []string{"ITERATION Cart.items", "ITERATION Cart.items", "ITERATION Cart.items"},
		},
		{
			name: "toolkit functions mutate or aggregate",
			body: `func (c *Cart) F(i Item) bool {
				sort.Slice(c.items, func(a, b int) bool { return a < b })
				slices.Reverse(c.items)
				return slices.Contains(c.items, i)
			}`,
			want: []string{"MUTATION Cart.items", "MUTATION Cart.items", "AGGREGATION Cart.items"},
		},
		{
			name: "size, emptiness, point reads, replacement and delegation are not handlings",
			body: `func (c *Cart) F(other []Item) (Item, int) {
				if c.items == nil || len(c.items) == 0 || cap(c.items) == 0 { c.items = make([]Item, 0) }
				c.items = other
				c.items = nil
				price, ok := c.prices["a"]
				_ = ok
				tail := c.items[1:]
				_ = tail
				return c.items[0], price
			}`,
			want: nil,
		},
		{
			name: "local slices and parameters are not fields",
			body: `func F(items []Item) { local := []Item{}; local = append(local, items...); for range items {} }`,
			want: nil,
		},
		{
			name: "a variable of unknown type is not resolved",
			body: `func load() *Cart { return nil }
			func F() { c := load(); c.items = append(c.items, Item{}) }`,
			want: nil,
		},
		{
			name: "parameters, constructed values and package variables have known types",
			body: `func F(p *Cart) {
				a := Cart{}
				b := &Cart{}
				c := new(Cart)
				var d Cart
				for range p.items {}
				for range a.items {}
				for range b.items {}
				for range c.items {}
				for range d.items {}
				for range shared.items {}
			}`,
			want: []string{
				"ITERATION Cart.items", "ITERATION Cart.items", "ITERATION Cart.items",
				"ITERATION Cart.items", "ITERATION Cart.items", "ITERATION Cart.items",
			},
		},
		{
			name: "nested field paths keep every step",
			body: `func (o *Order) F() { for range o.cart.items {} }`,
			want: []string{"ITERATION Order.cart.items"},
		},
		{
			name: "local aliases are followed, including pointers and intermediate structs",
			body: `func (o *Order) F(i Item) {
				items := o.cart.items
				items = append(items, i)
				for range items {}
				p := &o.cart.prices
				(*p)["a"] = 1
				cart := o.cart
				clear(cart.items)
			}`,
			want: []string{
				"MUTATION Order.cart.items", "ITERATION Order.cart.items",
				"MUTATION Order.cart.prices", "MUTATION Order.cart.items",
			},
		},
		{
			name: "an alias ends when the variable receives something else",
			body: `func (c *Cart) F(other []Item) { items := c.items; items = other; items = append(items, Item{}) }`,
			want: nil,
		},
		{
			name: "closures are inspected as part of the enclosing behavior",
			body: `func (c *Cart) F() func() { return func() { for range c.items {} } }`,
			want: []string{"ITERATION Cart.items"},
		},
		{
			name: "a loop variable shadows a known variable",
			body: `func (c *Cart) F(carts []struct{ items []Item }) { for _, c := range carts { for range c.items {} } }`,
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handlingsOf(t, "F", tt.body)
			if strings.Join(got, "; ") != strings.Join(tt.want, "; ") {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestInspect_DescribesTypeShapes(t *testing.T) {
	src := []byte(`
package shop

import (
	"sync"

	billing "example.com/shop/money"
)

type Items []Item
type Lookup = map[string]Item
type Item struct{}
type Stack[T any] struct{ elems []T }

func (s *Stack[T]) Push(v T) {}

type Cart struct {
	sync.Mutex
	*Item
	items   Items
	direct  []Item
	pointer *[]Item
	grid    [3][3]int
	lookup  Lookup
	raw     []byte
	text    [8]rune
	ledger  billing.Ledger
	stack   Stack[Item]
	a, b    int
}
`)
	art, err := golang.Inspect("shop.go", src)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if art.PackageName != "shop" {
		t.Errorf("got package name %q, want shop", art.PackageName)
	}
	wantImports := []artifact.Import{{Path: "sync"}, {Alias: "billing", Path: "example.com/shop/money"}}
	if fmt.Sprint(art.Imports) != fmt.Sprint(wantImports) {
		t.Errorf("got imports %v, want %v", art.Imports, wantImports)
	}

	types := map[string]artifact.TypeSpec{}
	for _, spec := range art.Types {
		types[spec.Name] = spec
	}
	if got := types["Items"]; got.Underlying.Shape != artifact.ShapeCollection || got.IsAlias {
		t.Errorf("Items: got %+v, want a defined type over a collection", got)
	}
	if got := types["Lookup"]; got.Underlying.Shape != artifact.ShapeCollection || !got.IsAlias {
		t.Errorf("Lookup: got %+v, want an alias of a collection", got)
	}
	if got := findBehavior(t, art, "Push").OwnerType; got != "Stack" {
		t.Errorf("generic receiver: got owner %q, want Stack", got)
	}

	collection := artifact.Reference{Shape: artifact.ShapeCollection}
	opaque := artifact.Reference{Shape: artifact.ShapeOpaque}
	want := []struct {
		name     string
		ref      artifact.Reference
		embedded bool
	}{
		{"Mutex", artifact.Named("sync", "Mutex"), true},
		{"Item", artifact.Named("", "Item"), true},
		{"items", artifact.Named("", "Items"), false},
		{"direct", collection, false},
		{"pointer", collection, false},
		{"grid", collection, false},
		{"lookup", artifact.Named("", "Lookup"), false},
		{"raw", opaque, false},
		{"text", opaque, false},
		{"ledger", artifact.Named("billing", "Ledger"), false},
		{"stack", artifact.Named("", "Stack"), false},
		{"a", artifact.Named("", "int"), false},
		{"b", artifact.Named("", "int"), false},
	}
	fields := types["Cart"].Fields
	if len(fields) != len(want) {
		t.Fatalf("got %d fields, want %d: %+v", len(fields), len(want), fields)
	}
	for i, w := range want {
		got := fields[i]
		if got.Name != w.name || got.Type != w.ref || got.IsEmbedded != w.embedded {
			t.Errorf("field %d: got (%s, %+v, embedded=%v), want (%s, %+v, embedded=%v)",
				i, got.Name, got.Type, got.IsEmbedded, w.name, w.ref, w.embedded)
		}
		if got.IsCollection != (w.ref.Shape == artifact.ShapeCollection) {
			t.Errorf("field %s: IsCollection=%v disagrees with its shape", got.Name, got.IsCollection)
		}
	}
}
