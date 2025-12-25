package models

type Member struct {
	RoomID string `db:"room_id"`
	UserID string `db:"user_id"`
}
