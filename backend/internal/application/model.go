package application

import "time"

type Application struct {
	ID        string    `db:"id"`
	JobID     string    `db:"job_id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	Resume    string    `db:"resume"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
