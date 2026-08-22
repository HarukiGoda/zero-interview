package job

import (
	"context"

	"connectrpc.com/connect"
	jobv1 "github.com/HarukiGoda/zero-interview/backend/gen/job/v1"
	"github.com/HarukiGoda/zero-interview/backend/gen/job/v1/jobv1connect"
	"github.com/HarukiGoda/zero-interview/backend/internal/auth"
)

// NOTE: Auth interceptor ensures that the user ID is already injected into the context.
type Handler struct {
	jobv1connect.UnimplementedJobServiceHandler
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateJob(ctx context.Context, req *connect.Request[jobv1.CreateJobRequest]) (*connect.Response[jobv1.CreateJobResponse], error) {
	userID, err := auth.GetUserID(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	r := req.Msg.GetJob()
	reqJob := &Job{
		UserID:      userID,
		Title:       r.GetTitle(),
		Description: r.GetDescription(),
		Status:      r.GetStatus(),
	}
	job, err := h.service.CreateJob(ctx, reqJob)

	if err != nil {
		return nil, err
	}

	res := connect.NewResponse(&jobv1.CreateJobResponse{JobId: job.ID})
	return res, nil
}

func (h *Handler) ListJobs(ctx context.Context, req *connect.Request[jobv1.ListJobsRequest]) (*connect.Response[jobv1.ListJobsResponse], error) {
	userID, err := auth.GetUserID(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	jobs, err := h.service.ListJobs(ctx, userID)
	if err != nil {
		return nil, err
	}

	value := make([]*jobv1.Job, len(jobs))
	for i, job := range jobs {
		value[i] = &jobv1.Job{
			JobId:       job.ID,
			Title:       job.Title,
			Description: job.Description,
			Status:      job.Status,
		}
	}

	res := connect.NewResponse(&jobv1.ListJobsResponse{Jobs: value})
	return res, nil
}
