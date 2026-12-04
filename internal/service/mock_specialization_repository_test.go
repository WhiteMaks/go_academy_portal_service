package service

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockSpecializationRepository struct {
	createSpecializationV1Func func(ctx context.Context, name string) (database.RootSpecialization, error)
	getSpecializationsV1Func   func(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error)
	countSpecializationsV1Func func(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error)
	getSpecializationV1Func    func(ctx context.Context, id int64) (database.RootSpecialization, error)
	updateSpecializationV1Func func(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error)
}

func (m *mockSpecializationRepository) CreateSpecializationV1(ctx context.Context, name string) (database.RootSpecialization, error) {
	return m.createSpecializationV1Func(ctx, name)
}

func (m *mockSpecializationRepository) GetSpecializationsV1(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
	return m.getSpecializationsV1Func(ctx, params)
}

func (m *mockSpecializationRepository) CountSpecializationsV1(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error) {
	return m.countSpecializationsV1Func(ctx, params)
}

func (m *mockSpecializationRepository) GetSpecializationV1(ctx context.Context, id int64) (database.RootSpecialization, error) {
	return m.getSpecializationV1Func(ctx, id)
}

func (m *mockSpecializationRepository) UpdateSpecializationV1(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error) {
	return m.updateSpecializationV1Func(ctx, params)
}
