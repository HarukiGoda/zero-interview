package job

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateJob(ctx context.Context, job *Job) (*Job, error) {
	query := `
		INSERT INTO jobs (user_id, title, description, status)
		VALUES (:user_id, :title, :description, :status)
		RETURNING id, user_id, title, description, status, created_at, updated_at
	`

	stmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	createdJob := &Job{}
	if err := stmt.GetContext(ctx, createdJob, job); err != nil {
		return nil, err
	}

	return createdJob, nil
}

func (r *Repository) GetJobByID(ctx context.Context, id string) (*Job, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	job := &Job{}
	if err := r.db.GetContext(ctx, job, query, id); err != nil {
		return nil, err
	}

	return job, nil
}

// todo: implement filtering and pagination
func (r *Repository) ListJobs(ctx context.Context, userID string) ([]*Job, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM jobs
		WHERE user_id = $1
	`

	jobs := []*Job{}
	if err := r.db.SelectContext(ctx, &jobs, query, userID); err != nil {
		return nil, err
	}

	return jobs, nil
}
