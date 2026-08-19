package model

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (c Coordinate) Valid() bool {
	return c.Latitude >= -90 && c.Latitude <= 90 && c.Longitude >= -180 && c.Longitude <= 180
}
func (c Coordinate) NorthOf(other Coordinate) bool { return c.Latitude > other.Latitude }
func (c Coordinate) EastOf(other Coordinate) bool  { return c.Longitude > other.Longitude }
func (c Coordinate) Shift(lat, lon float64) Coordinate {
	c.Latitude += lat
	c.Longitude += lon
	return c
}
func (c Coordinate) Rounded() Coordinate {
	return Coordinate{Latitude: float64(int(c.Latitude*100)) / 100, Longitude: float64(int(c.Longitude*100)) / 100}
}
func (c Coordinate) Pair() [2]float64 { return [2]float64{c.Latitude, c.Longitude} }
func (c Coordinate) Same(other Coordinate) bool {
	return c.Latitude == other.Latitude && c.Longitude == other.Longitude
}
func (c Coordinate) StringValue() string {
	return string(rune('0'+int(c.Latitude))) + ":" + string(rune('0'+int(c.Longitude)))
}
