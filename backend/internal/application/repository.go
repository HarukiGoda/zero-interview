package application

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetApplicationByID(ctx context.Context, id string) (*Application, error) {
	query := "SELECT id, job_id, name, email, reesume, status, created_at, updated_at FROM applications WHERE id = $1"

	var application Application
	err := r.db.GetContext(ctx, &application, query, id)
	if err != nil {
		return nil, err
	}

	return &application, nil
}

func (r *Repository) CreateApplication(ctx context.Context, application *Application) (*Application, error) {
	query := `
			INSERT INTO applications (job_id, name, email, resume, status)
			VALUES (:job_id, :name, :email, :resume, :status)
			RETURNING id, created_at, updated_at
	`
	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer nstmt.Close()

	createdApplication := *application
	err = nstmt.GetContext(ctx, &createdApplication, application)
	if err != nil {
		return nil, err
	}

	return &createdApplication, nil
}

func (r *Repository) ListApplicationsByJobID(ctx context.Context, jobID string) ([]*Application, error) {
	query := `
	SELECT id, job_id, name, email, resume, status, created_at, updated_at
	FROM applications
	WHERE job_id = $1`

	var applications []*Application
	err := r.db.SelectContext(ctx, &applications, query, jobID)
	if err != nil {
		return nil, err
	}

	return applications, nil
}
