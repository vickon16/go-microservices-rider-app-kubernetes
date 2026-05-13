package types

type Route struct {
	Distance float64     `json:"distance"`
	Duration float64     `json:"duration"`
	Geometry []*Geometry `json:"geometry"`
}

type Geometry struct {
	Coordinates []*Coordinate `json:"coordinates"`
}

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type PreviewTripRequest struct {
	UserID      string     `json:"user_id"`
	Pickup      Coordinate `json:"pickup"`
	Destination Coordinate `json:"destination"`
}
