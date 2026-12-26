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
