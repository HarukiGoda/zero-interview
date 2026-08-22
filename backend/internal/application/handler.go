package application

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	applicationv1 "github.com/HarukiGoda/zero-interview/backend/gen/application/v1"
	"github.com/HarukiGoda/zero-interview/backend/internal/auth"
	"github.com/HarukiGoda/zero-interview/backend/internal/job"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	service    *Service
	jobService *job.Service
}

func NewHandler(service *Service, jobService *job.Service) *Handler {
	return &Handler{
		service:    service,
		jobService: jobService,
	}
}

// use auth.interceptor
func (h *Handler) GetApplication(ctx context.Context, req *connect.Request[applicationv1.GetApplicationRequest]) (*connect.Response[applicationv1.GetApplicationResponse], error) {
	userID, err := auth.GetUserID(ctx)
	// we don't need to check the error here because the interceptor will handle it, but we can still check if the userID is empty
	if err != nil || userID == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	app, err := h.service.GetApplicationByID(ctx, req.Msg.GetApplicationId())
	if err != nil || app == nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	job, err := h.jobService.GetJob(ctx, app.JobID)
	if err != nil || job == nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	if job.UserID != userID {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("permission denied"))
	}

	res := &applicationv1.Application{
		Id:        app.ID,
		JobId:     app.JobID,
		Status:    app.Status,
		Name:      app.Name,
		Email:     app.Email,
		CreatedAt: timestamppb.New(app.CreatedAt),
		UpdatedAt: timestamppb.New(app.UpdatedAt),
	}

	return connect.NewResponse(&applicationv1.GetApplicationResponse{
		Application: res,
	}), nil
}

func (h *Handler) CreateApplication(ctx context.Context, req *connect.Request[applicationv1.CreateApplicationRequest]) (*connect.Response[applicationv1.CreateApplicationResponse], error) {
	a := req.Msg.GetApplication()
	app := &Application{
		JobID:  a.GetJobId(),
		Status: a.GetStatus(),
		Name:   a.GetName(),
		Email:  a.GetEmail(),
	}

	created, err := h.service.CreateApplication(ctx, app)
	if err != nil {
		return nil, err
	}

	res := &applicationv1.CreateApplicationResponse{
		Application: &applicationv1.Application{
			Id:        created.ID,
			JobId:     created.JobID,
			Status:    created.Status,
			Name:      created.Name,
			Email:     created.Email,
			CreatedAt: timestamppb.New(created.CreatedAt),
			UpdatedAt: timestamppb.New(created.UpdatedAt),
		},
	}

	return connect.NewResponse(res), nil
}

// use auth.interceptor
func (h *Handler) ListApplications(ctx context.Context, req *connect.Request[applicationv1.ListApplicationsRequest]) (*connect.Response[applicationv1.ListApplicationsResponse], error) {
	userID, err := auth.GetUserID(ctx)
	// we don't need to check the error here because the interceptor will handle it, but we can still check if the userID is empty
	if err != nil || userID == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	jobID := req.Msg.GetJobId()
	if jobID == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	job, err := h.jobService.GetJob(ctx, jobID)
	if err != nil || job == nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	if job.UserID != userID {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("permission denied"))
	}

	applications, err := h.service.ListApplicationsByJobID(ctx, jobID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	var res []*applicationv1.Application
	for _, app := range applications {
		res = append(res, &applicationv1.Application{
			Id:        app.ID,
			JobId:     app.JobID,
			Status:    app.Status,
			Name:      app.Name,
			Email:     app.Email,
			CreatedAt: timestamppb.New(app.CreatedAt),
			UpdatedAt: timestamppb.New(app.UpdatedAt),
		})
	}

	return connect.NewResponse(&applicationv1.ListApplicationsResponse{Applications: res}), nil
}

func (h *Handler) ListAllApplications(ctx context.Context, req *connect.Request[applicationv1.ListAllApplicationsRequest]) (*connect.Response[applicationv1.ListAllApplicationsResponse], error) {
	userID, err := auth.GetUserID(ctx)

	if err != nil || userID == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	jobIDs := req.Msg.GetJobIds()
	if len(jobIDs) == 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("job_ids is required"))
	}

	var applications []*Application

	for _, jobID := range jobIDs {
		job, err := h.jobService.GetJob(ctx, jobID)
		if err != nil || job == nil {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}

		if job.UserID != userID {
			return nil, connect.NewError(connect.CodePermissionDenied, errors.New("permission denied"))
		}

		app, err := h.service.ListApplicationsByJobID(ctx, jobID)

		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}

		applications = append(applications, app...)
	}

	var res []*applicationv1.Application
	for _, app := range applications {
		res = append(res, &applicationv1.Application{
			Id:        app.ID,
			JobId:     app.JobID,
			Status:    app.Status,
			Name:      app.Name,
			Email:     app.Email,
			CreatedAt: timestamppb.New(app.CreatedAt),
			UpdatedAt: timestamppb.New(app.UpdatedAt),
		})
	}

	return connect.NewResponse(&applicationv1.ListAllApplicationsResponse{Applications: res}), nil
}
