package model

type DBPosition struct {
	PositionID int64  `db:"position_id"`
	Name       string `db:"name"`
}
