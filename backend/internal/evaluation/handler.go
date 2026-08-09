package evaluation

import (
	"context"

	"connectrpc.com/connect"
	evaluationv1 "github.com/HarukiGoda/zero-interview/backend/gen/evaluation/v1"
	"github.com/HarukiGoda/zero-interview/backend/internal/application"
	"github.com/HarukiGoda/zero-interview/backend/internal/auth"
	"github.com/HarukiGoda/zero-interview/backend/internal/job"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// under auth.interceptor, so we can get the user id from the context
type Handler struct {
	service            *Service
	applicationService *application.Service
	jobService         *job.Service
}

func NewHandler(service *Service, applicationService *application.Service) *Handler {
	return &Handler{
		service:            service,
		applicationService: applicationService,
	}
}

func (h *Handler) GetEvaluation(ctx context.Context, req *connect.Request[evaluationv1.GetEvaluationRequest]) (*connect.Response[evaluationv1.GetEvaluationResponse], error) {
	userID, err := auth.GetUserID(ctx)
	if err != nil || userID == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	id := req.Msg.GetId()

	application, err := h.applicationService.GetApplicationByID(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	job, err := h.jobService.GetJob(ctx, application.JobID)

	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	if job.UserID != userID {
		return nil, connect.NewError(connect.CodePermissionDenied, err)
	}

	evaluation, err := h.service.GetEvaluationByApplicationID(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	res := &evaluationv1.Evaluation{
		Id:            evaluation.ID,
		ApplicationId: evaluation.ApplicationID,
		Score:         evaluation.Score,
		Summary:       evaluation.Summary,
		Concerns:      evaluation.Concerns,
		CreatedAt:     timestamppb.New(evaluation.CreatedAt),
	}

	return connect.NewResponse(&evaluationv1.GetEvaluationResponse{
		Evaluation: res,
	}), nil
}

func (h *Handler) ListEvaluations(ctx context.Context, req *connect.Request[evaluationv1.ListEvaluationsRequest]) (*connect.Response[evaluationv1.ListEvaluationsResponse], error) {
	userID, err := auth.GetUserID(ctx)
	if err != nil || userID == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	id := req.Msg.GetJobId()

	job, err := h.jobService.GetJob(ctx, id)

	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	if job.UserID != userID {
		return nil, connect.NewError(connect.CodePermissionDenied, err)
	}

	evaluations, err := h.service.ListEvaluationsByJobID(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	res := make([]*evaluationv1.Evaluation, 0, len(evaluations))
	for _, evaluation := range evaluations {
		res = append(res, &evaluationv1.Evaluation{
			Id:            evaluation.ID,
			ApplicationId: evaluation.ApplicationID,
			Score:         evaluation.Score,
			Summary:       evaluation.Summary,
			Concerns:      evaluation.Concerns,
			CreatedAt:     timestamppb.New(evaluation.CreatedAt),
		})
	}

	return connect.NewResponse(&evaluationv1.ListEvaluationsResponse{
		Evaluations: res,
	}), nil
}
