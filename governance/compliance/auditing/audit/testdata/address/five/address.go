// Package address models a Brazilian address under the gate Strictly holds itself to: no type
// holds more than five fields (max_fields: 5).
//
// Five fields leave room to keep one question in one type, one level deep. The eight fields of
// the flat record fall into three groups, each answering one question and taking at least one
// decision that the flat record left to its callers. Callers ask the root (address.Label()) and
// each group answers for its part.
//
//	Address         how is it written on an envelope?
//	├── Premises    where on the street?    line 1: "Av. Paulista, 1578, apto 42"; no number reads "s/n"
//	├── Locality    which district and city? "Bela Vista, São Paulo/SP"; State is one of the 27 UFs
//	└── PostalCode  which postal code?      the Country decides the format: "01310-100" in Brazil
package address

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Address answers "how is this address written on an envelope?". It decides the lines and their
// order: the premises on line 1, the locality and the postal code on line 2.
type Address struct {
	premises Premises
	locality Locality
	postal   PostalCode
}

// NewAddress joins the place on the street, the place in the country and its postal code.
func NewAddress(premises Premises, locality Locality, postal PostalCode) Address {
	return Address{premises: premises, locality: locality, postal: postal}
}

// Label writes the address as the lines of an envelope, e.g. "Av. Paulista, 1578, apto 42" and
// "Bela Vista, São Paulo/SP, 01310-100".
func (a Address) Label() []string {
	return []string{a.premises.Line(), a.locality.String() + ", " + a.postal.String()}
}

// Premises answers "where on the street?" (logradouro and door). It decides how line 1 is
// written: the number is text ("123-A", "km 12"), an absent number reads "s/n" (sem número), and
// the complement follows it.
type Premises struct {
	street     string
	number     string
	complement string
}

// NewPremises places a door, by its number and an optional complement, on a street.
func NewPremises(street, number, complement string) Premises {
	return Premises{
		street:     strings.TrimSpace(street),
		number:     strings.TrimSpace(number),
		complement: strings.TrimSpace(complement),
	}
}

// Line writes line 1 of the address, e.g. "Av. Paulista, 1578, apto 42" or "Rua Projetada, s/n".
func (p Premises) Line() string {
	line := p.street + ", " + cmp.Or(p.number, "s/n")
	if p.complement == "" {
		return line
	}
	return line + ", " + p.complement
}

// Locality answers "which district and city?" (bairro, cidade, UF). It decides how they are
// named together, since a district name repeats from one city to the next and a city name from
// one state to the next.
type Locality struct {
	district string
	city     string
	state    State
}

// NewLocality places a district in its city and state.
func NewLocality(district, city string, state State) Locality {
	return Locality{district: district, city: city, state: state}
}

// String names the locality, e.g. "Bela Vista, São Paulo/SP".
func (l Locality) String() string {
	return l.district + ", " + l.city + "/" + string(l.state)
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
