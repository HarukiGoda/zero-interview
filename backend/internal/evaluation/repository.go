package evaluation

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

func (r *Repository) CreateEvaluation(ctx context.Context, evaluation *Evaluation) (*Evaluation, error) {
	query := `
	INSERT INTO evaluations (application_id, score, summary, concerns)
	VALUES (:application_id, :score, :summary, :concerns)
	RETURNING id, created_at, updated_at
	`

	namedstmt, err := r.db.PrepareNamed(query)
	if err != nil {
		return nil, err
	}
	defer namedstmt.Close()

	createdEvaluation := Evaluation{
		ApplicationID: evaluation.ApplicationID,
		Score:         evaluation.Score,
		Summary:       evaluation.Summary,
		Concerns:      evaluation.Concerns,
	}
	err = namedstmt.GetContext(ctx, &createdEvaluation, evaluation)
	if err != nil {
		return nil, err
	}

	return &createdEvaluation, nil
}

func (r *Repository) GetEvaluationByID(ctx context.Context, id string) (*Evaluation, error) {
	query := `
	SELECT id, application_id, score, summary, concerns, created_at, updated_at
	FROM evaluations
	WHERE id = $1
	`

	var evaluation Evaluation
	err := r.db.GetContext(ctx, &evaluation, query, id)
	if err != nil {
		return nil, err
	}

	return &evaluation, nil
}

func (r *Repository) ListEvaluationsByJobID(ctx context.Context, applicationID string) ([]*Evaluation, error) {
	query := `
	SELECT id, job_id, application_id, score, summary, concerns, created_at, updated_at
	FROM evaluations
	WHERE job_id = $1
	`

	var evaluations []*Evaluation
	err := r.db.SelectContext(ctx, &evaluations, query, applicationID)
	if err != nil {
		return nil, err
	}

	return evaluations, nil
}
