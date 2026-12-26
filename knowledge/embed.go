// Package knowledge holds the written specification behind every axiom.
package knowledge

import "embed"

// Specs contains one Markdown specification per axiom, stored at <category>/<axiom>.md.
//
//go:embed */*.md
var Specs embed.FS
