package artifact_test

import (
	"testing"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

var (
	collection = artifact.Reference{Shape: artifact.ShapeCollection}
	structured = artifact.Reference{Shape: artifact.ShapeStruct}
)

func TestProject_NatureOf(t *testing.T) {
	money := &artifact.Artifact{
		Package: "example.com/shop/go-money", PackageName: "money",
		Types: []artifact.TypeSpec{{Name: "Ledger", Underlying: collection}},
	}
	shop := &artifact.Artifact{
		Package: "example.com/shop", PackageName: "shop",
		Imports: []artifact.Import{
			{Path: "example.com/shop/go-money"},
			{Alias: "db", Path: "database/sql"},
		},
		Types: []artifact.TypeSpec{
			{Name: "Items", Underlying: collection},
			{Name: "Lookup", Underlying: collection, IsAlias: true},
			{Name: "Basket", Underlying: artifact.Named("", "Items"), IsAlias: true},
			{Name: "Wishlist", Underlying: artifact.Named("", "Items")},
			{Name: "Cart", Underlying: structured, Fields: []artifact.FieldSpec{{Name: "owner"}}},
			{Name: "Special", Underlying: artifact.Named("", "Cart")},
			{Name: "Loop", Underlying: artifact.Named("", "Loop"), IsAlias: true},
		},
	}
	project := artifact.Assemble([]*artifact.Artifact{money, shop, nil})

	tests := []struct {
		name      string
		ref       artifact.Reference
		wantShape artifact.Shape
		wantType  string // name of the declared type behind the nature; empty for none
	}{
		{"literal collection is direct", collection, artifact.ShapeCollection, ""},
		{"defined type over a collection is its own type", artifact.Named("", "Items"), artifact.ShapeCollection, "Items"},
		{"alias of a collection stays direct", artifact.Named("", "Lookup"), artifact.ShapeCollection, ""},
		{"alias of a defined collection type is that type", artifact.Named("", "Basket"), artifact.ShapeCollection, "Items"},
		{"defined type over a defined collection type is a new type", artifact.Named("", "Wishlist"), artifact.ShapeCollection, "Wishlist"},
		{"struct", artifact.Named("", "Cart"), artifact.ShapeStruct, "Cart"},
		{"defined type over a struct keeps its own identity", artifact.Named("", "Special"), artifact.ShapeStruct, "Special"},
		{"package named differently from its directory", artifact.Named("money", "Ledger"), artifact.ShapeCollection, "Ledger"},
		{"external library is opaque", artifact.Named("db", "Rows"), artifact.ShapeOpaque, ""},
		{"unknown qualifier is opaque", artifact.Named("nowhere", "Thing"), artifact.ShapeOpaque, ""},
		{"predeclared type is opaque", artifact.Named("", "string"), artifact.ShapeOpaque, ""},
		{"cyclic alias is opaque", artifact.Named("", "Loop"), artifact.ShapeOpaque, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := project.NatureOf(shop, tt.ref)
			if got.Shape != tt.wantShape || got.Declaration.Identity.Name != tt.wantType {
				t.Errorf("got (%s, %q), want (%s, %q)", got.Shape, got.Declaration.Identity.Name, tt.wantShape, tt.wantType)
			}
			if got.IsDirectCollection() != (tt.wantShape == artifact.ShapeCollection && tt.wantType == "") {
				t.Errorf("IsDirectCollection=%v disagrees with the expected nature", got.IsDirectCollection())
			}
		})
	}

	special := project.NatureOf(shop, artifact.Named("", "Special"))
	if len(special.Declaration.Spec.Fields) != 1 {
		t.Errorf("a defined type over a struct must expose that struct's fields, got %+v", special.Declaration.Spec.Fields)
	}
	if !project.Declares(artifact.Identity{Package: "example.com/shop", Name: "Cart"}) {
		t.Error("expected the project to declare shop.Cart")
	}
	if project.Declares(artifact.Identity{Package: "example.com/shop", Name: "Ledger"}) {
		t.Error("Ledger belongs to another package")
	}
}

func TestAccess_ReachingDoesNotShareStorage(t *testing.T) {
	base := artifact.Access{Root: artifact.Named("", "Order"), Path: []string{"cart"}}
	items := base.Reaching("items")
	prices := base.Reaching("prices")

	if !items.Matches(artifact.Access{Root: base.Root, Path: []string{"cart", "items"}}) {
		t.Errorf("unexpected path %v", items.Path)
	}
	if items.Matches(prices) || items.Matches(base) {
		t.Error("distinct fields must not match")
	}
	if base.ReachesField() != true || (artifact.Access{Root: base.Root}).ReachesField() {
		t.Error("only an access with a path reaches a field")
	}
}

func TestProject_LocateThroughElementsAndResults(t *testing.T) {
	lines := artifact.CollectionOf(artifact.Named("", "Line"))
	orders := artifact.CollectionOf(artifact.Named("", "Order"))
	sales := &artifact.Artifact{
		Package: "example.com/shop/sales", PackageName: "sales",
		Types: []artifact.TypeSpec{
			{Name: "Line", Underlying: structured, Fields: []artifact.FieldSpec{{Name: "tags", Type: collection}}},
			{Name: "Order", Underlying: structured, Fields: []artifact.FieldSpec{{Name: "lines", Type: lines}}},
			{Name: "Orders", Underlying: orders},
			{Name: "Book", Underlying: structured, Fields: []artifact.FieldSpec{
				{Name: "orders", Type: artifact.Named("", "Orders")},
				{Name: "recent", Type: orders},
			}},
			{Name: "Clock", Underlying: artifact.Named("", "int")},
		},
		Behaviors: []artifact.Behavior{
			{Name: "Latest", OwnerType: "Book", Result: artifact.Named("", "Order")},
			{Name: "All", OwnerType: "Book", Result: artifact.Named("", "Orders")},
			{Name: "First", OwnerType: "Orders", Result: artifact.Named("", "Order")},
			{Name: "Today", OwnerType: "Clock", Result: artifact.Named("", "Order")},
			{Name: "Open", Result: artifact.Named("", "Book")},
			{Name: "Recent", Result: orders},
			{Name: "Count", OwnerType: "Book"},
		},
	}
	app := &artifact.Artifact{
		Package: "example.com/shop/app", PackageName: "app",
		Imports: []artifact.Import{{Path: "example.com/shop/sales"}},
	}
	project := artifact.Assemble([]*artifact.Artifact{sales, app})
	book := artifact.Access{Root: artifact.Named("", "Book")}

	tests := []struct {
		name   string
		within *artifact.Artifact
		access artifact.Access
		want   string // label of the located possession; empty when it must not be found
	}{
		{"element of a defined collection field", sales, book.Reaching("orders").Element().Reaching("lines"), "Order.lines"},
		{"element of a direct collection field", sales, book.Reaching("recent").Element().Reaching("lines"), "Order.lines"},
		{"element of an element", sales, book.Reaching("recent").Element().Reaching("lines").Element().Reaching("tags"), "Line.tags"},
		{"element of a collection variable", sales, artifact.Access{Root: orders}.Element().Reaching("lines"), "Order.lines"},
		{"result of a method", sales, book.Calling("Latest").Reaching("lines"), "Order.lines"},
		{"result of a method of a defined collection", sales, book.Calling("All").Calling("First").Reaching("lines"), "Order.lines"},
		{"result of a method of an opaque defined type", sales, artifact.Access{Root: artifact.Named("", "Clock")}.Calling("Today").Reaching("lines"), "Order.lines"},
		{"result of a function of the package", sales, artifact.Access{Root: artifact.Result("", "Open")}.Reaching("orders"), "Book.orders"},
		{"result of a function of an imported package", app, artifact.Access{Root: artifact.Result("sales", "Open")}.Reaching("orders"), "Book.orders"},
		{"element of the result of a function", sales, artifact.Access{Root: artifact.Result("", "Recent")}.Element().Reaching("lines"), "Order.lines"},
		{"a conversion reads as the type it converts to", sales, artifact.Access{Root: artifact.Result("", "Book")}.Reaching("orders"), "Book.orders"},
		{"a method that returns nothing leads nowhere", sales, book.Calling("Count").Reaching("lines"), ""},
		{"an unknown method leads nowhere", sales, book.Calling("Missing").Reaching("lines"), ""},
		{"an unknown function leads nowhere", sales, artifact.Access{Root: artifact.Result("", "missing")}.Reaching("orders"), ""},
		{"an element of a struct leads nowhere", sales, book.Element().Reaching("orders"), ""},
		{"an element of untyped elements leads nowhere", sales, artifact.Access{Root: collection}.Element().Reaching("lines"), ""},
		{"a path that ends at an element is not a field", sales, book.Reaching("recent").Element(), ""},
		{"a path that ends at a result is not a field", sales, book.Calling("Latest"), ""},
		{"a function of a package that is not imported", sales, artifact.Access{Root: artifact.Result("app", "Open")}.Reaching("orders"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			possession, found := project.Locate(tt.within, tt.access)
			if got := labelOf(possession, found); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func labelOf(possession artifact.Possession, found bool) string {
	if !found {
		return ""
	}
	return possession.Label()
}

func TestProject_FluentMethodsReachAcrossFilesAndImports(t *testing.T) {
	builder := func(path, pkg, method string) *artifact.Artifact {
		return &artifact.Artifact{
			Path: path, Package: pkg,
			Behaviors: []artifact.Behavior{
				{Name: method, OwnerType: "Query", ReturnType: "Query"},
				{Name: "Run", OwnerType: "Query", ReturnType: "Rows"},
			},
		}
	}
	caller := &artifact.Artifact{
		Path: "app/report.go", Package: "example.com/shop/app",
		Imports: []artifact.Import{{Path: "example.com/shop/query"}},
	}
	project := artifact.Assemble([]*artifact.Artifact{
		caller,
		builder("app/filter.go", "example.com/shop/app", "Where"),
		builder("query/query.go", "example.com/shop/query", "Limit"),
		builder("other/other.go", "example.com/shop/other", "Skip"),
	})

	fluent := project.FluentMethods(caller)
	if !fluent["Where"] || !fluent["Limit"] {
		t.Errorf("got %v, want the fluent methods of the package and of its imports", fluent)
	}
	if fluent["Skip"] || fluent["Run"] {
		t.Errorf("got %v, want neither a package that is not imported nor a method that returns another type", fluent)
	}
	fluent["Polluted"] = true
	if project.FluentMethods(caller)["Polluted"] {
		t.Error("the caller must not be able to change what the project knows")
	}
}
