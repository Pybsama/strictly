// Package address models a Brazilian address with coordinates under the gate Strictly holds
// itself to: no type holds more than five fields (max_fields: 5).
//
// It is the five-field version of the sibling example five, after the system starts to carry
// coordinates. Real coordinates bring six fields: a latitude, a longitude and an altitude, the
// datum they were measured in, the accuracy claimed and the source that produced them. They
// answer two questions none of the groups answered, so they become two more groups instead of
// six loose fields: where the point lies, in which reference system (Point, four fields), and how
// far it can be trusted (Trust, two fields). The root now holds five groups: it is full, and the
// next question will have to open a level of its own.
//
//	Address          which place is this?      the lines of the envelope; the same spot on the map?
//	├── Premises     where on the street?      line 1: "Av. Paulista, 1578, apto 42"; no number reads "s/n"
//	├── Locality     which district and city?  "Bela Vista, São Paulo/SP"; State is one of the 27 UFs
//	├── PostalCode   which postal code?        the Country decides the format: "01310-100" in Brazil
//	├── Point        where on the globe, in which reference system?
//	│                                          valid ranges; distances only between comparable datums
//	└── Trust        how far can it be trusted? the uncertainty radius, never below what the Source allows
package address

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Address answers "which place is this?", for the post, which reads an envelope, and for the
// map, which reads coordinates. It decides the lines of the envelope and their order (the
// premises on line 1, the locality and the postal code on line 2), and when two addresses mark
// the same spot on the map: their points lie within the uncertainty of both.
type Address struct {
	premises Premises
	locality Locality
	postal   PostalCode
	point    Point
	trust    Trust
}

// NewAddress joins the place on the street, the place in the country, its postal code, its point
// on the globe and how far that point can be trusted.
func NewAddress(premises Premises, locality Locality, postal PostalCode, point Point, trust Trust) Address {
	return Address{premises: premises, locality: locality, postal: postal, point: point, trust: trust}
}

// Label writes the address as the lines of an envelope, e.g. "Av. Paulista, 1578, apto 42" and
// "Bela Vista, São Paulo/SP, 01310-100".
func (a Address) Label() []string {
	return []string{a.premises.Line(), a.locality.String() + ", " + a.postal.String()}
}

// DistanceTo measures, in meters, how far this place lies from another. It refuses two points
// whose datums cannot be compared.
func (a Address) DistanceTo(other Address) (float64, error) {
	return a.point.DistanceTo(other.point)
}

// SameSpot decides whether two addresses mark the same place on the map: their points lie no
// farther apart than the uncertainty radii of both together.
func (a Address) SameSpot(other Address) (bool, error) {
	distance, err := a.DistanceTo(other)
	if err != nil {
		return false, err
	}
	return distance <= a.trust.Radius()+other.trust.Radius(), nil
}

// FindsTheDoor tells a courier whether the point alone leads to the door.
func (a Address) FindsTheDoor() bool {
	return a.trust.FindsTheDoor()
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

// Point answers "where on the globe, and in which reference system?". It decides which points
// exist (a latitude between -90 and 90 degrees, a longitude between -180 and 180, an altitude
// between -500 m and 9,000 m) and how far apart two of them lie, only when their datums can be
// compared.
type Point struct {
	latitude  float64
	longitude float64
	altitude  float64
	datum     Datum
}

// NewPoint accepts a point only within the ranges of latitude, longitude and altitude.
func NewPoint(latitude, longitude, altitude float64, datum Datum) (Point, error) {
	if !onEarth(latitude, longitude) || !inAir(altitude) {
		return Point{}, fmt.Errorf("(%v, %v, %v m) is not a point on Earth", latitude, longitude, altitude)
	}
	return Point{latitude: latitude, longitude: longitude, altitude: altitude, datum: datum}, nil
}

// DistanceTo measures, in meters, the straight line to another point: the great-circle arc and
// the difference in altitude, taken as the two sides of a right triangle (close enough over the
// short distances where altitude matters). It refuses two points whose datums cannot be compared.
func (p Point) DistanceTo(other Point) (float64, error) {
	if !p.datum.ComparableWith(other.datum) {
		return 0, fmt.Errorf("%s and %s cannot be compared without a conversion", p.datum, other.datum)
	}
	arc := greatCircle(p.latitude, p.longitude, other.latitude, other.longitude)
	return math.Hypot(arc, other.altitude-p.altitude), nil
}

// Datum answers "in which reference system?": a latitude and a longitude name a place only
// together with the datum they were measured in. It decides which datums exist and which pairs
// can be compared as they are.
type Datum string

const (
	// SIRGAS2000 is the official geodetic datum of Brazil.
	SIRGAS2000 Datum = "SIRGAS 2000"
	// WGS84 is the datum GPS receivers report in.
	WGS84 Datum = "WGS 84"
	// SAD69 is the South American datum of 1969, which SIRGAS 2000 replaced in Brazil.
	SAD69 Datum = "SAD 69"
	// CorregoAlegre is the older Brazilian datum, still found on old maps.
	CorregoAlegre Datum = "Córrego Alegre"
)

// datums holds the datums the example knows; geocentric holds those centered on the Earth's
// mass, which agree with each other to a few centimeters.
var (
	datums     = []Datum{SIRGAS2000, WGS84, SAD69, CorregoAlegre}
	geocentric = []Datum{SIRGAS2000, WGS84}
)

// ParseDatum accepts a datum only when it is one the example knows, e.g. "SIRGAS 2000" or
// "wgs 84".
func ParseDatum(name string) (Datum, error) {
	for _, datum := range datums {
		if strings.EqualFold(strings.TrimSpace(name), string(datum)) {
			return datum, nil
		}
	}
	return "", fmt.Errorf("%q is not a known datum", name)
}

// ComparableWith decides whether positions in two datums can be compared as they are. The same
// datum always can. SIRGAS 2000 and WGS 84 differ by centimeters, so the example treats them as
// one at the meter precision it works in (a simplification); any other pair lies tens of meters
// apart and must be converted first, which the example does not do.
func (d Datum) ComparableWith(other Datum) bool {
	return d == other || slices.Contains(geocentric, d) && slices.Contains(geocentric, other)
}

// Trust answers "how far can the position be trusted?". It decides the radius, in meters, within
// which the true place lies (the accuracy claimed, but never less than its source allows), and
// whether that radius is narrow enough to find the door.
type Trust struct {
	accuracy float64
	source   Source
}

// doorRadius is the widest uncertainty, in meters, that still leads a courier to the door.
const doorRadius = 20.0

// NewTrust accepts the accuracy a source claims, in meters, only when it is not negative.
func NewTrust(accuracy float64, source Source) (Trust, error) {
	if accuracy < 0 || math.IsNaN(accuracy) {
		return Trust{}, fmt.Errorf("an accuracy of %v m is not a radius", accuracy)
	}
	return Trust{accuracy: accuracy, source: source}, nil
}

// Radius is the uncertainty of the position, in meters: the accuracy claimed, or the least
// uncertainty its source allows, whichever is wider.
func (t Trust) Radius() float64 {
	return max(t.accuracy, t.source.LeastUncertainty())
}

// FindsTheDoor decides whether the position alone leads to the door: its radius is 20 m or less.
func (t Trust) FindsTheDoor() bool {
	return t.Radius() <= doorRadius
}

// Source answers "where did the position come from?". It decides the least uncertainty a
// position from it can claim. The figures are a simplification of the example: a GPS receiver
// reports its own accuracy, a geocoder places the address on its block, no better than 30 m, and
// coordinates typed by hand are trusted to no better than 100 m.
type Source string

const (
	// GPS is a fix taken by a receiver at the place.
	GPS Source = "gps"
	// Geocoded is a position a geocoder computed from the written address.
	Geocoded Source = "geocoded"
	// Typed is a position somebody typed by hand.
	Typed Source = "typed"
)

// leastUncertainty holds, in meters, the narrowest radius each source can claim.
var leastUncertainty = map[Source]float64{GPS: 0, Geocoded: 30, Typed: 100}

// ParseSource accepts a source only when it is one the example knows.
func ParseSource(name string) (Source, error) {
	source := Source(strings.ToLower(strings.TrimSpace(name)))
	if _, known := leastUncertainty[source]; !known {
		return "", fmt.Errorf("%q is not a known source of a position", name)
	}
	return source, nil
}

// LeastUncertainty is the narrowest radius, in meters, a position from this source can claim.
func (s Source) LeastUncertainty() float64 {
	return leastUncertainty[s]
}

// earthRadius is the mean radius of the Earth, in meters.
const earthRadius = 6_371_000.0

// onEarth reports whether a latitude and a longitude, in degrees, lie within their ranges.
func onEarth(latitude, longitude float64) bool {
	return math.Abs(latitude) <= 90 && math.Abs(longitude) <= 180
}

// inAir reports whether an altitude, in meters, lies between the shore of the Dead Sea and above
// the top of Everest: from -500 m to 9,000 m.
func inAir(altitude float64) bool {
	return altitude >= -500 && altitude <= 9000
}

// greatCircle measures, in meters, the arc over the Earth's surface between two positions given
// in degrees (the haversine formula, on a sphere of the mean radius).
func greatCircle(fromLatitude, fromLongitude, toLatitude, toLongitude float64) float64 {
	radians := math.Pi / 180
	latitudes := (toLatitude - fromLatitude) * radians
	longitudes := (toLongitude - fromLongitude) * radians
	haversine := math.Pow(math.Sin(latitudes/2), 2) +
		math.Cos(fromLatitude*radians)*math.Cos(toLatitude*radians)*math.Pow(math.Sin(longitudes/2), 2)
	return 2 * earthRadius * math.Asin(math.Sqrt(haversine))
}
