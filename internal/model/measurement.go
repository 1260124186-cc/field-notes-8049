package model

type Measurement struct {
	Name    string  `json:"name"`
	Value   float64 `json:"value"`
	Unit    string  `json:"unit"`
	Quality string  `json:"quality"`
}

func (m Measurement) Valid() bool                          { return m.Name != "" && m.Unit != "" && m.Quality != "" }
func (m Measurement) IsApproximate() bool                  { return m.Quality == "estimated" }
func (m Measurement) Key() string                          { return m.Name + ":" + m.Unit }
func (m Measurement) WithQuality(value string) Measurement { m.Quality = value; return m }
func (m Measurement) Bounded(min, max float64) bool        { return m.Value >= min && m.Value <= max }
func (m Measurement) Normalize() Measurement {
	if m.Quality == "" {
		m.Quality = "observed"
	}
	return m
}
func (m Measurement) SameKind(other Measurement) bool {
	return m.Name == other.Name && m.Unit == other.Unit
}
func (m Measurement) Delta(other Measurement) float64 { return m.Value - other.Value }
