// Package address is the starting point of the worked example of Object Calisthenics rule 8, in a
// system that also carries coordinates: a Brazilian address as one flat record of fourteen fields.
//
// The six new fields were bolted on, one more feature at a time: the latitude and the longitude
// first, then the altitude, the datum they were measured in, the accuracy a receiver claims and
// the source of the position. The type still takes no decision, so every caller decides on its
// own which datums can be compared, how far a geocoded position can be trusted and when two
// addresses mark the same spot. The siblings fivemap and twomap show how the questions the fields
// answer absorb them instead.
package address

// Address carries a Brazilian address and its position on the map, field by field.
type Address struct {
	Street     string  // logradouro, e.g. "Av. Paulista"
	Number     string  // e.g. "1578", "123-A", "km 12", or empty
	Complement string  // e.g. "apto 42"
	District   string  // bairro, e.g. "Bela Vista"
	City       string  // e.g. "São Paulo"
	State      string  // UF, e.g. "SP"
	PostalCode string  // CEP, e.g. "01310100"
	Country    string  // e.g. "BR"
	Latitude   float64 // degrees, e.g. -23.5614
	Longitude  float64 // degrees, e.g. -46.6559
	Altitude   float64 // meters above sea level, e.g. 760
	Datum      string  // e.g. "SIRGAS 2000", "WGS 84", "SAD 69"
	Accuracy   float64 // meters the receiver claims, e.g. 5
	Source     string  // e.g. "gps", "geocoded", "typed"
}
