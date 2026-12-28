// Package address is the starting point of the worked example of Object Calisthenics rule 8: a
// Brazilian address as one flat record of eight fields.
//
// Nothing here is wrong as a record: a form, an API payload or a database row carries exactly
// these fields. But the type takes no decision, so every caller decides on its own how an absent
// number is written, which states exist and how a CEP is formatted. The siblings five and two
// group the fields by the question each set answers, and give each group its decision.
package address

// Address carries a Brazilian address, field by field.
type Address struct {
	Street     string // logradouro, e.g. "Av. Paulista"
	Number     string // e.g. "1578", "123-A", "km 12", or empty
	Complement string // e.g. "apto 42"
	District   string // bairro, e.g. "Bela Vista"
	City       string // e.g. "São Paulo"
	State      string // UF, e.g. "SP"
	PostalCode string // CEP, e.g. "01310100"
	Country    string // e.g. "BR"
}
