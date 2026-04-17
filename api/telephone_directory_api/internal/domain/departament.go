package domain

type Department struct {
	ID     int64       `json:"id"`
	Name   string      `json:"name"`
	Parent *Department `json:"parent,omitempty"`
}
