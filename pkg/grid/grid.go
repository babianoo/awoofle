// Package grid splits the world into squares of about 500 by 500 meters, so
// that posts near a place can be found without looking at every post.
//
// Every post is saved with the key of its square. The database has a hash
// index on those keys, which makes it a hash map from a square to the posts
// in it. To find the posts near a place, look up 9 keys: the place's own
// square and the 8 around it. That takes the same time whether there are a
// hundred posts or a million.
//
// Why the 8 around it too: a dog can stand right at the edge of its square,
// and then its closest neighbor is in the next one. Since a square is never
// narrower than 500 meters, everything within 500 meters is always in one of
// the 9. They also contain places a bit further away (up to about 1.4 km), so
// check the real distance of what you find.
package grid

import (
	"fmt"
	"math"
)

// rowHeight is the height of a square in degrees of latitude. One degree of
// latitude is about 111 km everywhere, so this is 500 meters.
//
// Never change it once there are posts: their saved keys would be wrong.
const rowHeight = 0.0045

// Cell returns the key of the square that a place is in, like "9270:37293":
// the row, counted from the equator, and the column, counted from longitude
// -180.
func Cell(lat, lng float64) string {
	row := rowOf(lat)
	return key(row, columnOf(row, lng))
}

// Around returns the keys of the square that a place is in and the 8 squares
// around it.
func Around(lat, lng float64) []string {
	keys := make([]string, 0, 9)
	middle := rowOf(lat)
	for row := middle - 1; row <= middle+1; row++ {
		// Work out the column again for each row, because rows have
		// different numbers of columns (see columnsIn).
		column, columns := columnOf(row, lng), columnsIn(row)
		for _, step := range []int{-1, 0, 1} {
			// The world is round: after the last column comes the first.
			keys = append(keys, key(row, (column+step+columns)%columns))
		}
	}
	return keys
}

// Middle returns the middle of the square that a place is in.
//
// It's what other people get to see instead of the place itself. Every place
// in a square has the same middle, so it only tells in which square a dog is.
func Middle(lat, lng float64) (middleLat, middleLng float64) {
	row := rowOf(lat)
	middleLat = (float64(row) + 0.5) * rowHeight
	middleLng = (float64(columnOf(row, lng))+0.5)/float64(columnsIn(row))*360 - 180
	// 5 decimals are about a meter.
	return math.Round(middleLat*1e5) / 1e5, math.Round(middleLng*1e5) / 1e5
}

// earthRadius is in meters.
const earthRadius = 6_371_000

// Distance returns how many meters two places are apart, in a straight line
// over the ground (the haversine formula).
func Distance(lat1, lng1, lat2, lng2 float64) float64 {
	const radians = math.Pi / 180
	sinLat := math.Sin((lat2 - lat1) * radians / 2)
	sinLng := math.Sin((lng2 - lng1) * radians / 2)
	h := sinLat*sinLat + math.Cos(lat1*radians)*math.Cos(lat2*radians)*sinLng*sinLng
	return 2 * earthRadius * math.Asin(math.Sqrt(min(h, 1)))
}

func rowOf(lat float64) int {
	return int(math.Floor(lat / rowHeight))
}

// columnsIn returns how many squares fit in a row, all the way around the
// world.
//
// The circle around the world is longest at the equator and gets shorter
// towards the poles, by the cosine of the latitude. So a row in Norway has
// fewer columns than one in Tbilisi. If all rows had the same number, squares
// in Norway would be only half as wide. Rounding down makes the squares a
// tiny bit wider than 500 meters, never narrower.
func columnsIn(row int) int {
	middle := (float64(row) + 0.5) * rowHeight
	columns := int(360 * math.Cos(middle*math.Pi/180) / rowHeight)
	return max(columns, 1) // at the poles themselves
}

func columnOf(row int, lng float64) int {
	columns := columnsIn(row)
	column := int(math.Floor((lng + 180) / 360 * float64(columns)))
	// Longitudes 180 and -180 are the same line, and a map that was dragged
	// around the world can give more than 180.
	return ((column % columns) + columns) % columns
}

func key(row, column int) string {
	return fmt.Sprintf("%d:%d", row, column)
}
