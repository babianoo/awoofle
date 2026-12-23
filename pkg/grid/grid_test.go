package grid

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

type place struct {
	name     string
	lat, lng float64
}

var places = []place{
	{"Tbilisi", 41.7151, 44.8271},
	{"equator, longitude 0", 0, 0},
	{"northern Norway", 69.6492, 18.9553},
	{"Sydney", -33.8688, 151.2093},
	{"New York", 40.7829, -73.9654},
	{"Fiji, just before longitude 180", -16.8, 179.9999},
	{"Fiji, just after longitude 180", -16.8, -179.9999},
}

// The promise that "Is this the same dog?" depends on: nothing within 500
// meters is ever missed, and nothing far away is ever found.
func TestAroundFindsExactlyWhatIsNear(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) // the same "random" places every time
	for _, p := range places {
		for range 20_000 {
			// Start anywhere in the area, not always at the same spot in
			// the square.
			lat := p.lat + random.Float64()*0.02
			lng := p.lng + random.Float64()*0.02
			direction := random.Float64() * 2 * math.Pi

			nearLat, nearLng := walk(lat, lng, direction, random.Float64()*500)
			if !slices.Contains(Around(lat, lng), Cell(nearLat, nearLng)) {
				t.Fatalf("%s: (%f, %f) is within 500 m of (%f, %f) but wasn't found",
					p.name, nearLat, nearLng, lat, lng)
			}

			farLat, farLng := walk(lat, lng, direction, 1500+random.Float64()*5000)
			if slices.Contains(Around(lat, lng), Cell(farLat, farLng)) {
				t.Fatalf("%s: (%f, %f) is more than 1.5 km from (%f, %f) but was found",
					p.name, farLat, farLng, lat, lng)
			}
		}
	}
}

// What other people see of a place must not say more than which square it's in.
func TestMiddleOnlyTellsTheSquare(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	middles := map[string][2]float64{}
	for _, p := range places {
		for range 20_000 {
			lat := p.lat + random.Float64()*0.02
			lng := p.lng + random.Float64()*0.02
			cell := Cell(lat, lng)
			middleLat, middleLng := Middle(lat, lng)

			if got := Cell(middleLat, middleLng); got != cell {
				t.Fatalf("%s: the middle of %s is in %s", p.name, cell, got)
			}
			// js/map.js draws a circle of 360 meters around it.
			if d := Distance(lat, lng, middleLat, middleLng); d > 360 {
				t.Fatalf("%s: (%f, %f) is %.0f m from the middle", p.name, lat, lng, d)
			}
			middle := [2]float64{middleLat, middleLng}
			if before, ok := middles[cell]; ok && before != middle {
				t.Fatalf("%s: %s has two middles: %v and %v", p.name, cell, before, middle)
			}
			middles[cell] = middle
		}
	}
}

func TestDistance(t *testing.T) {
	for _, tt := range []struct {
		name                   string
		lat1, lng1, lat2, lng2 float64
		want                   float64 // in meters, about
	}{
		{"the same place", 41.7, 44.8, 41.7, 44.8, 0},
		{"0.001 degrees north", 41.7, 44.8, 41.701, 44.8, 111},
		{"0.001 degrees east, in Tbilisi", 41.7, 44.8, 41.7, 44.801, 83},
		{"Tbilisi to Batumi", 41.7151, 44.8271, 41.6168, 41.6367, 265_000},
		{"across longitude 180", 0, 179.999, 0, -179.999, 222},
	} {
		if got := Distance(tt.lat1, tt.lng1, tt.lat2, tt.lng2); math.Abs(got-tt.want) > 1+tt.want/100 {
			t.Errorf("%s: got %.0f m, want %.0f m", tt.name, got, tt.want)
		}
	}
}

func TestAroundIsNineDifferentSquares(t *testing.T) {
	for _, p := range places {
		keys := Around(p.lat, p.lng)
		slices.Sort(keys)
		if len(slices.Compact(keys)) != 9 {
			t.Errorf("%s: want 9 different squares, got %v", p.name, keys)
		}
		if !slices.Contains(keys, Cell(p.lat, p.lng)) {
			t.Errorf("%s: the place's own square is missing", p.name)
		}
	}
}

func TestSquaresAre500MetersWide(t *testing.T) {
	for _, p := range places {
		row := rowOf(p.lat)
		circle := 2 * math.Pi * earthRadius * math.Cos(p.lat*math.Pi/180)
		width := circle / float64(columnsIn(row))
		if width < 500 || width > 502 {
			t.Errorf("%s: squares are %.1f m wide", p.name, width)
		}
	}
}

// Posts are saved with these keys. If this test fails, the keys of all
// existing posts are wrong too, so change the code back and not the test.
func TestKeysNeverChange(t *testing.T) {
	for _, tt := range []struct {
		lat, lng float64
		want     string
	}{
		{41.7151, 44.8271, "9270:37293"},
		{0, 0, "0:39999"},
		{-33.8688, 151.2093, "-7527:61111"},
	} {
		if got := Cell(tt.lat, tt.lng); got != tt.want {
			t.Errorf("Cell(%v, %v) = %q, want %q", tt.lat, tt.lng, got, tt.want)
		}
	}
}

// walk returns where you end up after walking some meters in a straight line.
// The direction is an angle in radians, where 0 is north.
func walk(lat, lng, direction, meters float64) (float64, float64) {
	const degrees = 180 / math.Pi
	north := meters * math.Cos(direction) / earthRadius * degrees
	east := meters * math.Sin(direction) / earthRadius * degrees / math.Cos(lat/degrees)
	return lat + north, lng + east
}
