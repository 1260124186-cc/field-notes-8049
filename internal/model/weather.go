package model

type Weather struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
	WindSpeed   float64 `json:"wind_speed"`
	Summary     string  `json:"summary"`
}

func (w Weather) Valid() bool { return w.Humidity >= 0 && w.Humidity <= 100 && w.WindSpeed >= 0 }
func (w Weather) Comfortable() bool {
	return w.Temperature >= 10 && w.Temperature <= 28 && w.Humidity >= 30 && w.Humidity <= 70
}
func (w Weather) Dry() bool                        { return w.Humidity < 30 }
func (w Weather) Windy() bool                      { return w.WindSpeed > 30 }
func (w Weather) WithSummary(value string) Weather { w.Summary = value; return w }
func (w Weather) Range(other Weather) float64      { return w.Temperature - other.Temperature }
func (w Weather) Label() string                    { return w.Summary }
func (w Weather) Stable() bool                     { return w.Valid() && !w.Windy() }
