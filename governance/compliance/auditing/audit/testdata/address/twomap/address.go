// Package address models a Brazilian address with coordinates under Object Calisthenics rule 8,
// at its strictest: no type holds more than two fields (max_fields: 2).
//
// It is the two-field tree of the sibling example two, after the system starts to carry
// coordinates: a latitude, a longitude and an altitude, the datum they were measured in, the
// accuracy claimed and the source that produced them. A third field is not bolted onto the root:
// the new fields bring a new question, "where is it on the map?", and the old root becomes the
// answer to the other one, "how is it written on an envelope?". The root now coordinates those
// two collaborators, and each new question splits the coordinates further, two by two.
//
//	Address                   which place is this?
//	├── PostalAddress         how is it written on an envelope?
//	│   ├── Premises          where on the street?    line 1: "Av. Paulista, 1578, apto 42"
//	│   │   └── Door          which door?             an absent number reads "s/n"
//	│   └── Locality          where is it?            line 2: "Bela Vista, São Paulo/SP, 01310-100"
//	│       ├── District      which district?
//	│       │   └── City      which city?             "São Paulo/SP"; State is one of the 27 UFs
//	│       └── PostalCode    which postal code?      the Country decides the format
//	└── Position              where on the map, and how sure?   the same spot, within both uncertainties
//	    ├── Fix               in which reference system?        distances only between comparable datums
//	    │   ├── Location      where in space?                   the straight line over the arc and the climb
//	    │   │   └── Point     where on the surface?             valid ranges; the great-circle distance
//	    │   └── Datum         which datum?                      SIRGAS 2000 and WGS 84 compare; others refuse
//	    └── Trust             how far can it be trusted?        the uncertainty radius; whether it finds the door
//	        └── Source        where did it come from?           the least uncertainty each source can claim
package address

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Address answers "which place is this?", for the two audiences that ask: the post, which reads
// an envelope, and the map, which reads coordinates. It decides which part answers each of them.
type Address struct {
	postal   PostalAddress
	position Position
}

// NewAddress joins how a place is written with where it lies.
func NewAddress(postal PostalAddress, position Position) Address {
	return Address{postal: postal, position: position}
}

// Label writes the address as the lines of an envelope.
func (a Address) Label() []string {
	return a.postal.Label()
}

// DistanceTo measures, in meters, how far this place lies from another.
func (a Address) DistanceTo(other Address) (float64, error) {
	return a.position.DistanceTo(other.position)
}

// SameSpot tells whether two addresses mark the same place on the map.
func (a Address) SameSpot(other Address) (bool, error) {
	return a.position.SameSpot(other.position)
}

// FindsTheDoor tells a courier whether the position alone leads to the door.
func (a Address) FindsTheDoor() bool {
	return a.position.FindsTheDoor()
}

// PostalAddress answers "how is it written on an envelope?". It decides the order of the lines:
// the premises first, the locality second.
type PostalAddress struct {
	premises Premises
	locality Locality
}

// NewPostalAddress joins the place on the street with the place in the country.
func NewPostalAddress(premises Premises, locality Locality) PostalAddress {
	return PostalAddress{premises: premises, locality: locality}
}

// Label writes the address as the lines of an envelope.
func (p PostalAddress) Label() []string {
	return []string{p.premises.Line(), p.locality.Line()}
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

// Position answers "where on the map, and how sure are we?". It decides when two positions mark
// the same spot: their fixes lie no farther apart than the uncertainty radii of both together.
type Position struct {
	fix   Fix
	trust Trust
}

// NewPosition joins a fix with how far it can be trusted.
func NewPosition(fix Fix, trust Trust) Position {
	return Position{fix: fix, trust: trust}
}

// DistanceTo measures, in meters, how far this position lies from another.
func (p Position) DistanceTo(other Position) (float64, error) {
	return p.fix.DistanceTo(other.fix)
}

// SameSpot decides whether two positions mark the same place, within the uncertainty of both.
func (p Position) SameSpot(other Position) (bool, error) {
	distance, err := p.DistanceTo(other)
	if err != nil {
		return false, err
	}
	return distance <= p.trust.Radius()+other.trust.Radius(), nil
}

// FindsTheDoor tells whether the position alone leads to the door.
func (p Position) FindsTheDoor() bool {
	return p.trust.FindsTheDoor()
}

// Fix answers "in which reference system was the location measured?". It decides whether two
// fixes can be measured against each other: only when their datums can be compared.
type Fix struct {
	location Location
	datum    Datum
}

// NewFix places a location in the datum it was measured in.
func NewFix(location Location, datum Datum) Fix {
	return Fix{location: location, datum: datum}
}

// DistanceTo measures, in meters, the straight line to another fix. It refuses two fixes whose
// datums cannot be compared.
func (f Fix) DistanceTo(other Fix) (float64, error) {
	if !f.datum.ComparableWith(other.datum) {
		return 0, fmt.Errorf("%s and %s cannot be compared without a conversion", f.datum, other.datum)
	}
	return f.location.DistanceTo(other.location), nil
}

// Location answers "where in space?": a point on the surface and its altitude. It decides which
// altitudes exist (from -500 m to 9,000 m) and the straight line between two locations: the
// great-circle arc and the difference in altitude, taken as the two sides of a right triangle
// (close enough over the short distances where altitude matters).
type Location struct {
	point    Point
	altitude float64
}

// NewLocation raises a point to an altitude, in meters, only within the range of altitudes.
func NewLocation(point Point, altitude float64) (Location, error) {
	if !inAir(altitude) {
		return Location{}, fmt.Errorf("%v m is not an altitude on Earth", altitude)
	}
	return Location{point: point, altitude: altitude}, nil
}

// DistanceTo measures, in meters, the straight line to another location.
func (l Location) DistanceTo(other Location) float64 {
	return math.Hypot(l.point.DistanceTo(other.point), other.altitude-l.altitude)
}

// Point answers "where on the surface?". It decides which points exist (a latitude between -90
// and 90 degrees, a longitude between -180 and 180) and the great-circle arc between two of them.
type Point struct {
	latitude  float64
	longitude float64
}

// NewPoint accepts a point only within the ranges of latitude and longitude.
func NewPoint(latitude, longitude float64) (Point, error) {
	if !onEarth(latitude, longitude) {
		return Point{}, fmt.Errorf("(%v, %v) is not a point on Earth", latitude, longitude)
	}
	return Point{latitude: latitude, longitude: longitude}, nil
}

// DistanceTo measures, in meters, the great-circle arc to another point.
func (p Point) DistanceTo(other Point) float64 {
	return greatCircle(p.latitude, p.longitude, other.latitude, other.longitude)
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
