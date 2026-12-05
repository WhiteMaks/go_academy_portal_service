package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockSpecializationService struct {
	createSpecializationV1Func func(ctx context.Context, request model.PostSpecializationV1Request) (model.SpecializationV1Response, error)
	getSpecializationsV1Func   func(ctx context.Context, query model.GetSpecializationsV1Query) (model.GetSpecializationsV1Response, error)
	getSpecializationV1Func    func(ctx context.Context, id int64) (model.SpecializationV1Response, error)
	updateSpecializationV1Func func(ctx context.Context, id int64, request model.PutSpecializationV1Request) (model.SpecializationV1Response, error)
}

func (m *mockSpecializationService) CreateSpecializationV1(ctx context.Context, request model.PostSpecializationV1Request) (model.SpecializationV1Response, error) {
	return m.createSpecializationV1Func(ctx, request)
}

func (m *mockSpecializationService) GetSpecializationsV1(ctx context.Context, query model.GetSpecializationsV1Query) (model.GetSpecializationsV1Response, error) {
	return m.getSpecializationsV1Func(ctx, query)
}

func (m *mockSpecializationService) GetSpecializationV1(ctx context.Context, id int64) (model.SpecializationV1Response, error) {
	return m.getSpecializationV1Func(ctx, id)
}

func (m *mockSpecializationService) UpdateSpecializationV1(ctx context.Context, id int64, request model.PutSpecializationV1Request) (model.SpecializationV1Response, error) {
	return m.updateSpecializationV1Func(ctx, id, request)
}
