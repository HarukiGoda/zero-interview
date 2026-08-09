package evaluation

import "time"

type Evaluation struct {
	ID            string    `db:"id"`
	ApplicationID string    `db:"application_id"`
	Score         int32     `db:"score"`
	Summary       string    `db:"summary"`
	Concerns      string    `db:"concerns"`
	CreatedAt     time.Time `db:"created_at"`
}
