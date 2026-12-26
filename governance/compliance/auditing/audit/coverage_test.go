package audit_test

import (
	"testing"

	"github.com/djurnel/strictly/governance/axioms/calisthenics/branching"
	"github.com/djurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/djurnel/strictly/governance/axioms/calisthenics/indentation"
	"github.com/djurnel/strictly/governance/axioms/demeter/trust"
)

func TestConduct_SeesControlFlowInsideClausesAndClosures(t *testing.T) {
	root := project(t, map[string]string{
		"go.mod": goMod,
		"flow/flow.go": `package flow

func Clauses(kind int, ready bool) int {
	switch kind {
	case 1:
		if ready {
			return 1
		}
	}
	return 0
}

func Closures(xs []int, each func(func(int))) {
	each(func(x int) {
		for range xs {
			if x > 0 {
				return
			}
		}
	})
}

func Flat(xs []int, each func(func(int))) {
	each(func(x int) {
		if x > 0 {
			return
		}
	})
}

func Chained(a, b bool) int {
	if a {
		return 1
	} else if b {
		return 2
	} else {
		return 3
	}
}

func Hidden(xs []int, each func(func(int))) {
	each(func(x int) {
		if x > 0 {
			return
		} else {
			return
		}
	})
}
`,
	})

	t.Run("a block inside a case or a closure counts from where it is written", func(t *testing.T) {
		assertViolations(t, found(t, root, ".", indentation.Axiom),
			"flow/flow.go:6 calisthenics/one-level-indentation",
			"flow/flow.go:16 calisthenics/one-level-indentation",
		)
	})

	t.Run("every else of a chain and an else inside a closure are reported", func(t *testing.T) {
		assertViolations(t, found(t, root, ".", branching.Axiom),
			"flow/flow.go:34 calisthenics/no-else",
			"flow/flow.go:36 calisthenics/no-else",
			"flow/flow.go:45 calisthenics/no-else",
		)
	})
}

func TestConduct_TrainWreckSeesArgumentsAndFluentBuildersOfTheProject(t *testing.T) {
	root := project(t, map[string]string{
		"go.mod": goMod,
		"query/query.go": `package query

type Query struct{ limit int }

func New() *Query                    { return &Query{} }
func (q *Query) Where(string) *Query { return q }
func (q *Query) Limit(n int) *Query  { q.limit = n; return q }
func (q *Query) Run() []string       { return nil }
`,
		"app/filter.go": `package app

type Filter struct{ active bool }

func (f *Filter) Active() *Filter { f.active = true; return f }
func (f *Filter) Recent() *Filter { return f }
func (f *Filter) Count() int      { return 0 }
`,
		"app/report.go": `package app

import (
	"fmt"

	"example.com/shop/query"
)

type Wallet struct{}

func (w *Wallet) Pocket() *Wallet { return nil }
func (w *Wallet) Money() int      { return 0 }

type Customer struct{}

func (c *Customer) Wallet() *Wallet { return nil }

func Report(q *query.Query, f *Filter, c *Customer) {
	q.Where("active").Limit(10).Run()
	f.Active().Recent().Count()
	fmt.Println(c.Wallet().Money())
}
`,
	})

	t.Run("builders of another file and of an imported package are fluent; a chain inside an argument is not hidden", func(t *testing.T) {
		assertViolations(t, found(t, root, ".", trust.Axiom), "app/report.go:21 demeter/train-wreck")
	})

	t.Run("a single-file target still knows the builders it uses", func(t *testing.T) {
		assertViolations(t, found(t, root, "app/report.go", trust.Axiom), "app/report.go:21 demeter/train-wreck")
	})
}

func TestConduct_CollectionsReachedThroughElementsAndResults(t *testing.T) {
	root := project(t, map[string]string{
		"go.mod": goMod,
		"sales/sales.go": `package sales

type Line struct{ Price int }

type Order struct {
	ID    string
	Lines []Line
}

type Book struct {
	Name   string
	Orders []Order
}

func Open() *Book { return &Book{} }

func (b *Book) Latest() *Order { return &Order{} }
`,
		"app/app.go": `package app

import "example.com/shop/sales"

func Discount(orders []sales.Order) {
	for _, o := range orders {
		clear(o.Lines)
	}
}

func Reset(b *sales.Book) {
	clear(b.Latest().Lines)
	clear(b.Orders[0].Lines)
}

func Fresh() {
	book := sales.Open()
	book.Orders = append(book.Orders, sales.Order{})
}

func Shadowed(b *sales.Book, each func(func(b int))) {
	each(func(b int) { _ = b })
	clear(b.Orders)
}
`,
	})

	got := conduct(t, root, "app", collections.Axiom)
	assertViolations(t, got,
		"app/app.go:7 collection 'Order.Lines' is mutated in 'Discount'",
		"app/app.go:12 collection 'Order.Lines' is mutated in 'Reset'",
		"app/app.go:13 collection 'Order.Lines' is mutated in 'Reset'",
		"app/app.go:18 collection 'Book.Orders' is mutated in 'Fresh'",
		"app/app.go:23 collection 'Book.Orders' is mutated in 'Shadowed'",
	)
}
