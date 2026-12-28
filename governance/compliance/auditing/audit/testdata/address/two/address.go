// Package address models a Brazilian address under Object Calisthenics rule 8, at its strictest:
// no type holds more than two fields (max_fields: 2).
//
// With two fields a type has only two shapes: one value and the behavior around it, or the
// coordination of two collaborators. Each type below answers one question about the address and
// takes at least one decision that the flat record left to its callers. Callers ask the root
// (address.Label()) and each level answers for its part; nobody walks the tree.
//
//	Address        how is it written on an envelope?
//	├── Premises   where on the street?        line 1: "Av. Paulista, 1578, apto 42"
//	│   └── Door   which door?                 an absent number reads "s/n"
//	└── Locality   where is it?                line 2: "Bela Vista, São Paulo/SP, 01310-100"
//	    ├── District    which district?
//	    │   └── City    which city?             "São Paulo/SP"; State is one of the 27 UFs
//	    └── PostalCode  which postal code?      the Country decides the format
package address

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Address answers "how is this address written on an envelope?". It decides the order of the
// lines: the premises first, the locality second.
type Address struct {
	premises Premises
	locality Locality
}

// NewAddress joins the place on the street with the place in the country.
func NewAddress(premises Premises, locality Locality) Address {
	return Address{premises: premises, locality: locality}
}

// Label writes the address as the lines of an envelope.
func (a Address) Label() []string {
	return []string{a.premises.Line(), a.locality.Line()}
}

// Premises answers "where on the street?". It decides how line 1 is written: the street, then
// the door.
type Premises struct {
	street string
	door   Door
}

// NewPremises places a door on a street.
func NewPremises(street string, door Door) Premises {
	return Premises{street: street, door: door}
}

// Line writes line 1 of the address, e.g. "Av. Paulista, 1578, apto 42".
func (p Premises) Line() string {
	return p.street + ", " + p.door.String()
}

// Door answers "which door?". It decides how a door is named: the number is text ("123-A",
// "km 12"), an absent number reads "s/n" (sem número), and the complement follows it.
type Door struct {
	number     string
	complement string
}

// NewDoor names a door by its number and an optional complement ("apto 42", "fundos").
func NewDoor(number, complement string) Door {
	return Door{number: strings.TrimSpace(number), complement: strings.TrimSpace(complement)}
}

// String names the door, e.g. "1578, apto 42" or "s/n".
func (d Door) String() string {
	number := cmp.Or(d.number, "s/n")
	if d.complement == "" {
		return number
	}
	return number + ", " + d.complement
}

// Locality answers "where is it?", beyond the street. It decides how line 2 is written: the
// district and its city, then the postal code.
type Locality struct {
	district District
	postal   PostalCode
}

// NewLocality joins a district with the postal code that delivers to it.
func NewLocality(district District, postal PostalCode) Locality {
	return Locality{district: district, postal: postal}
}

// Line writes line 2 of the address, e.g. "Bela Vista, São Paulo/SP, 01310-100".
func (l Locality) Line() string {
	return l.district.String() + ", " + l.postal.String()
}

// District answers "which district?" (bairro). It decides that a district is named with its
// city, since the same name repeats from one city to the next.
type District struct {
	name string
	city City
}

// NewDistrict places a district in its city.
func NewDistrict(name string, city City) District {
	return District{name: name, city: city}
}

// String names the district with its city, e.g. "Bela Vista, São Paulo/SP".
func (d District) String() string {
	return d.name + ", " + d.city.String()
}

// City answers "which city?". It decides how a city is named: with its state, since the same
// name repeats from one state to the next.
type City struct {
	name  string
	state State
}

// NewCity places a city in its state.
func NewCity(name string, state State) City {
	return City{name: name, state: state}
}

// String names the city with its state, e.g. "São Paulo/SP".
func (c City) String() string {
	return c.name + "/" + string(c.state)
}

// State is one of the 27 federative units of Brazil (UF), written by its two-letter code.
type State string

// states holds the 26 states and the Federal District.
var states = []State{
	"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO", "MA", "MT", "MS", "MG", "PA",
	"PB", "PR", "PE", "PI", "RJ", "RN", "RS", "RO", "RR", "SC", "SP", "SE", "TO",
}

// ParseState accepts a two-letter code only when it names one of the 27 UFs.
func ParseState(code string) (State, error) {
	state := State(strings.ToUpper(strings.TrimSpace(code)))
	if !slices.Contains(states, state) {
		return "", fmt.Errorf("%q is not a Brazilian state", code)
	}
	return state, nil
}

// PostalCode answers "which postal code?". It decides how a code is checked and written, by its
// country: in Brazil (CEP) it has 8 digits and is written "01310-100".
type PostalCode struct {
	country Country
	code    string
}

// Country is the country a postal code belongs to, by its ISO 3166 code.
type Country string

// Brazil is the country whose postal codes are CEPs.
const Brazil Country = "BR"

// NewPostalCode accepts a code in the format of its country.
func NewPostalCode(country Country, code string) (PostalCode, error) {
	digits := strings.ReplaceAll(strings.TrimSpace(code), "-", "")
	if country == Brazil && !isDigits(digits, 8) {
		return PostalCode{}, fmt.Errorf("%q is not a CEP: it has 8 digits", code)
	}
	return PostalCode{country: country, code: digits}, nil
}

// String writes the code as its country does, e.g. "01310-100" in Brazil.
func (p PostalCode) String() string {
	if p.country != Brazil {
		return p.code
	}
	return p.code[:5] + "-" + p.code[5:]
}

func isDigits(text string, length int) bool {
	return len(text) == length && strings.Trim(text, "0123456789") == ""
}
