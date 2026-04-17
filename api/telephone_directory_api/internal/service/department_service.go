package service

import (
	"context"
	"errors"
	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"

	"github.com/jackc/pgx/v5"
)

type DepartmentService struct {
	repo repository.DepartmentRepository
}

func NewDepartmentService(repo repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(ctx context.Context, req dto.CreateDepartmentRequest) (*domain.Department, error) {
	if req.ParentDepartmentID != nil && *req.ParentDepartmentID > 0 {
		parent, err := s.repo.GetByID(ctx, *req.ParentDepartmentID)
		if err != nil {
			if errors.Is(err, repository.ErrDepartmentNotFound) {
				return nil, repository.ErrInvalidParent
			}
			return nil, err
		}

		existingChild, err := s.repo.GetChild(ctx, parent.DepartmentID)
		if err == nil && existingChild != nil {
			return nil, repository.ErrDepartmentHasChild
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}

	dbDept := &model.DBDepartment{
		Name:               req.Name,
		ParentDepartmentID: req.ParentDepartmentID,
	}

	saved, err := s.repo.Create(ctx, dbDept)
	if err != nil {
		return nil, err
	}

	return s.toDomainWithParent(ctx, saved)
}

func (s *DepartmentService) GetByID(ctx context.Context, id int64) (*domain.Department, error) {
	dept, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toDomainWithParent(ctx, dept)
}

func (s *DepartmentService) GetAll(ctx context.Context) ([]*domain.Department, error) {
	depts, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	departments := make([]*domain.Department, len(depts))

	for _, dept := range depts {
		d, err := s.toDomainWithParent(ctx, dept)
		if err != nil {
			return nil, err
		}
		departments = append(departments, d)
	}

	return departments, nil
}

func (s *DepartmentService) Update(ctx context.Context, id int64, req dto.UpdateDepartmentRequest) (*domain.Department, error) {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.ParentDepartmentID != nil {
		if *req.ParentDepartmentID == id {
			return nil, repository.ErrCircularReference
		}

		_, err := s.repo.GetByID(ctx, *req.ParentDepartmentID)
		if err != nil {
			if errors.Is(err, repository.ErrDepartmentNotFound) {
				return nil, repository.ErrInvalidParent
			}
			return nil, err
		}

		isCircular, err := s.isDescendant(ctx, id, *req.ParentDepartmentID)
		if err != nil {
			return nil, err
		}
		if isCircular {
			return nil, repository.ErrCircularReference
		}

		current.ParentDepartmentID = req.ParentDepartmentID
	}

	if req.Name != nil {
		current.Name = *req.Name
	}

	if err := s.repo.Update(ctx, current); err != nil {
		return nil, err
	}

	return s.toDomainWithParent(ctx, current)
}

func (s *DepartmentService) isDescendant(ctx context.Context, startID, targetID int64) (bool, error) {
	child, err := s.repo.GetChild(ctx, startID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if child.DepartmentID == targetID {
		return true, nil
	}

	return s.isDescendant(ctx, child.DepartmentID, targetID)
}

func (s *DepartmentService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *DepartmentService) toDomainWithParent(ctx context.Context, db *model.DBDepartment) (*domain.Department, error) {
	dept := &domain.Department{
		ID:   db.DepartmentID,
		Name: db.Name,
	}

	if db.ParentDepartmentID != nil && *db.ParentDepartmentID > 0 {
		parent, err := s.repo.GetByID(ctx, *db.ParentDepartmentID)
		if err == nil {
			dept.Parent = &domain.Department{
				ID:   parent.DepartmentID,
				Name: parent.Name,
			}
		}
	}

	return dept, nil
}
