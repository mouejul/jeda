package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	repoMock "jeda-backend/internal/repository/mock"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
)

func TestLostReport_Create_Success(t *testing.T) {
	mockRepo := new(repoMock.LostReportRepository)
	svc := service.NewLostReportService(mockRepo)

	req := request.CreateLostReportRequest{
		ItemName:    "Wallet",
		Category:    "accessories",
		Description: "Black leather wallet",
	}

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.LostReport"), mock.AnythingOfType("[]domain.LostReportMedia")).Return(nil).Run(func(args mock.Arguments) {
		r := args.Get(1).(*domain.LostReport)
		r.ID = "report-123"
	})

	res, err := svc.Create(context.Background(), "user-123", req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "report-123", res.ID)
	assert.Equal(t, "open", res.Status)
	mockRepo.AssertExpectations(t)
}

func TestLostReport_Create_WithMedia(t *testing.T) {
	mockRepo := new(repoMock.LostReportRepository)
	svc := service.NewLostReportService(mockRepo)

	req := request.CreateLostReportRequest{
		ItemName: "Keys",
		Media: []request.MediaItem{
			{MediaType: "image", MediaURL: "https://example.com/photo.jpg"},
		},
	}

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.LostReport"), mock.AnythingOfType("[]domain.LostReportMedia")).Return(nil).Run(func(args mock.Arguments) {
		r := args.Get(1).(*domain.LostReport)
		r.ID = "report-456"
	})

	res, err := svc.Create(context.Background(), "user-123", req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "report-456", res.ID)
	mockRepo.AssertExpectations(t)
}

func TestLostReport_List_All(t *testing.T) {
	mockRepo := new(repoMock.LostReportRepository)
	svc := service.NewLostReportService(mockRepo)

	reports := []domain.LostReport{
		{ID: "r1", Status: domain.LostReportStatusOpen},
		{ID: "r2", Status: domain.LostReportStatusOpen},
	}

	mockRepo.On("FindAll", mock.Anything, 10, 0).Return(reports, nil)

	res, err := svc.List(context.Background(), "", 10, 0)

	assert.NoError(t, err)
	assert.Len(t, res, 2)
	mockRepo.AssertExpectations(t)
}

func TestLostReport_List_ByPlace(t *testing.T) {
	mockRepo := new(repoMock.LostReportRepository)
	svc := service.NewLostReportService(mockRepo)

	reports := []domain.LostReport{
		{ID: "r1", Status: domain.LostReportStatusOpen},
	}

	mockRepo.On("FindNearPlace", mock.Anything, "place-123", 10, 0).Return(reports, nil)

	res, err := svc.List(context.Background(), "place-123", 10, 0)

	assert.NoError(t, err)
	assert.Len(t, res, 1)
	mockRepo.AssertExpectations(t)
}

func TestLostReport_UpdateStatus_Success(t *testing.T) {
	mockRepo := new(repoMock.LostReportRepository)
	svc := service.NewLostReportService(mockRepo)

	mockRepo.On("UpdateStatus", mock.Anything, "report-123", "user-123", "found").Return(nil)

	err := svc.UpdateStatus(context.Background(), "report-123", "user-123", "found")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestLostReport_UpdateStatus_InvalidStatus(t *testing.T) {
	mockRepo := new(repoMock.LostReportRepository)
	svc := service.NewLostReportService(mockRepo)

	err := svc.UpdateStatus(context.Background(), "report-123", "user-123", "invalid")

	assert.Error(t, err)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}
