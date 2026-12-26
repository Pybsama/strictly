// Package naming julga o axioma calisthenics/no-abbreviations: os nomes declarados são escritos
// por extenso.
package naming

import (
	"strings"
	"unicode"
)

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "calisthenics/no-abbreviations"

// DefaultLength é o menor nome aceito sem estar na lista de permitidos.
const DefaultLength = 3

// words é um conjunto de palavras em minúsculas.
type words map[string]bool

// with devolve o conjunto acrescido das palavras dadas, em minúsculas.
func (w words) with(added []string) words {
	grown := make(words, len(w)+len(added))
	for word := range w {
		grown[word] = true
	}
	for _, word := range added {
		grown[strings.ToLower(word)] = true
	}
	return grown
}

// shortWords são os nomes curtos que são palavras inteiras ou siglas de uso universal.
var shortWords = words{
	"id": true, "ok": true, "io": true, "ip": true, "os": true, "db": true, "to": true, "of": true,
	"at": true, "in": true, "on": true, "by": true, "is": true, "as": true, "up": true, "go": true,
	"no": true, "or": true, "do": true,
}

// abbreviations são as abreviações conhecidas, cada uma com a palavra que ela encurta.
var abbreviations = map[string]string{
	"cfg": "configuration", "conf": "configuration", "msg": "message", "req": "request",
	"resp": "response", "tmp": "temporary", "buf": "buffer", "str": "string", "num": "number",
	"idx": "index", "cnt": "count", "mgr": "manager", "svc": "service", "srv": "server",
	"impl": "implementation", "util": "utility", "utils": "utilities", "btn": "button",
	"usr": "user", "pwd": "password", "addr": "address", "calc": "calculate", "desc": "description",
	"dst": "destination", "src": "source", "fn": "function", "obj": "object", "val": "value",
	"ptr": "pointer", "arr": "array", "elem": "element", "prev": "previous", "curr": "current",
	"cur": "current", "param": "parameter", "params": "parameters", "args": "arguments",
	"attr": "attribute", "attrs": "attributes", "ret": "result", "acc": "accumulator",
	"pkg": "package", "proc": "process", "ctrl": "control",
}

// Glossary governa quais nomes são aceitos: o tamanho mínimo, o que o projeto permite e o que
// ele proíbe além das abreviações conhecidas.
type Glossary struct {
	minLength int
	allowed   words
	forbidden words
}

// Adopt define o Glossary: o tamanho mínimo de um nome e as palavras que o projeto acrescenta
// às permitidas e às proibidas.
func Adopt(minLength int, allowed, forbidden []string) Glossary {
	if minLength <= 0 {
		minLength = DefaultLength
	}
	return Glossary{
		minLength: minLength,
		allowed:   shortWords.with(allowed),
		forbidden: words{}.with(forbidden),
	}
}

// verdict é o que o Glossary diz de um nome: a palavra recusada e o motivo, ou nada.
type verdict struct {
	word   string
	reason string
}

// judge devolve a primeira objeção a um nome: curto demais, ou com uma palavra abreviada.
func (g Glossary) judge(name string) (verdict, bool) {
	whole := strings.ToLower(name)
	if g.allowed[whole] {
		return verdict{}, false
	}
	if len([]rune(name)) < g.minLength {
		return verdict{word: name, reason: "is too short to say what it holds"}, true
	}
	return g.refuseAny(wordsOf(name))
}

// refuseAny devolve a objeção à primeira palavra recusada entre as de um nome.
func (g Glossary) refuseAny(written []string) (verdict, bool) {
	if len(written) == 0 {
		return verdict{}, false
	}
	if objection, refused := g.refuse(written[0]); refused {
		return objection, true
	}
	return g.refuseAny(written[1:])
}

// refuse devolve a objeção a uma palavra abreviada que o projeto não permitiu.
func (g Glossary) refuse(word string) (verdict, bool) {
	if g.allowed[word] {
		return verdict{}, false
	}
	if full, known := abbreviations[word]; known {
		return verdict{word: word, reason: "abbreviates '" + full + "'"}, true
	}
	if g.forbidden[word] {
		return verdict{word: word, reason: "is an abbreviation the project forbids"}, true
	}
	return verdict{}, false
}

// wordsOf separa um nome nas suas palavras, em minúsculas: orderID => order, id;
// HTTPServer => http, server; max_len => max, len.
func wordsOf(name string) []string {
	var found []string
	runes := []rune(name)
	start := 0
	for at := 1; at < len(runes); at++ {
		found, start = cut(found, runes, start, at)
	}
	return appendWord(found, runes[start:])
}

// cut fecha a palavra que termina onde outra começa, e devolve onde a seguinte começa.
func cut(found []string, runes []rune, start, at int) ([]string, int) {
	if !startsWord(runes, at) {
		return found, start
	}
	return appendWord(found, runes[start:at]), at
}

// appendWord acrescenta a palavra, sem os separadores e em minúsculas, quando sobra algo.
func appendWord(found []string, written []rune) []string {
	word := strings.ToLower(strings.Trim(string(written), "_"))
	if word == "" {
		return found
	}
	return append(found, word)
}

// startsWord informa se uma palavra começa na posição dada: depois de um separador, em uma
// maiúscula que segue uma minúscula ou um dígito, ou na última maiúscula de uma sigla (o S de HTTPServer).
func startsWord(runes []rune, at int) bool {
	previous, current := runes[at-1], runes[at]
	if previous == '_' {
		return current != '_'
	}
	if !unicode.IsUpper(current) {
		return false
	}
	if !unicode.IsUpper(previous) {
		return true
	}
	return at+1 < len(runes) && unicode.IsLower(runes[at+1])
}
