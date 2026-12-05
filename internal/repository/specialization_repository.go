package repository

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type SpecializationRepository interface {
	CreateSpecializationV1(ctx context.Context, name string) (database.RootSpecialization, error)
	GetSpecializationsV1(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error)
	CountSpecializationsV1(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error)
	GetSpecializationV1(ctx context.Context, id int64) (database.RootSpecialization, error)
	UpdateSpecializationV1(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error)
}

type specializationRepository struct {
	store database.Store
}

func NewSpecializationRepository(store database.Store) SpecializationRepository {
	return &specializationRepository{store: store}
}

func (r *specializationRepository) CreateSpecializationV1(ctx context.Context, name string) (database.RootSpecialization, error) {
	return r.store.CreateSpecializationV1(ctx, name)
}

func (r *specializationRepository) GetSpecializationsV1(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error) {
	return r.store.GetSpecializationsV1(ctx, params)
}

func (r *specializationRepository) CountSpecializationsV1(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error) {
	return r.store.CountSpecializationsV1(ctx, params)
}

func (r *specializationRepository) GetSpecializationV1(ctx context.Context, id int64) (database.RootSpecialization, error) {
	return r.store.GetSpecializationV1(ctx, id)
}

func (r *specializationRepository) UpdateSpecializationV1(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error) {
	return r.store.UpdateSpecializationV1(ctx, params)
}

var _ SpecializationRepository = (*specializationRepository)(nil)
