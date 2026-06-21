package database
import (
	"database/sql"
)

type Models struct {
	Users UserModel
	Events EventModel
	Attendance AttendanceModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Users: UserModel{DB: db},
		Events: EventModel{DB: db},
		Attendance: AttendanceModel{DB: db},
	}
}