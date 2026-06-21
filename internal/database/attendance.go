package database

import (
	"database/sql"
)

type AttendanceModel struct {
	DB *sql.DB
}

type Attendance struct {
	Id int `json:"id"`
	UserId int `json:"user_id"`
	EventId int `json:"event_id"`
}
