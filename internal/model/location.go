package model

type Location struct {
	Code      string  `json:"code"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Elevation float64 `json:"elevation"`
}

func (l Location) Valid() bool {
	return l.Code != "" && l.Latitude >= -90 && l.Latitude <= 90 && l.Longitude >= -180 && l.Longitude <= 180
}
func (l Location) Coordinates() [2]float64        { return [2]float64{l.Latitude, l.Longitude} }
func (l Location) Elevated() bool                 { return l.Elevation > 500 }
func (l Location) WithCode(code string) Location  { l.Code = code; return l }
func (l Location) SameRegion(other Location) bool { return l.Code == other.Code }
func (l Location) DistanceHint(other Location) float64 {
	lat := l.Latitude - other.Latitude
	lon := l.Longitude - other.Longitude
	if lat < 0 {
		lat = -lat
	}
	if lon < 0 {
		lon = -lon
	}
	return lat + lon
}
func (l Location) Label() string {
	if l.Code == "" {
		return "unknown"
	}
	return l.Code
}
