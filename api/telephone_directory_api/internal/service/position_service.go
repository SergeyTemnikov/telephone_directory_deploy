package service

import (
	"context"
	"errors"
	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
)

type PositionService struct {
	repo     repository.PositionRepository
	emplRepo repository.EmployeeRepository
}

func NewPositionService(repo repository.PositionRepository, emplRepo repository.EmployeeRepository) *PositionService {
	return &PositionService{repo: repo, emplRepo: emplRepo}
}

func (s *PositionService) Create(ctx context.Context, req dto.CreatePositionRequest) (*domain.Position, error) {
	dbPos := &model.DBPosition{
		Name: req.Name,
	}

	saved, err := s.repo.Create(ctx, dbPos)
	if err != nil {
		return nil, err
	}

	return s.toDomain(saved), nil
}

func (s *PositionService) Update(ctx context.Context, id int64, req dto.UpdatePositionRequest) (*domain.Position, error) {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	current.Name = *req.Name

	if err := s.repo.Update(ctx, current); err != nil {
		return nil, err
	}

	return s.toDomain(current), nil
}

func (s *PositionService) GetByID(ctx context.Context, id int64) (*domain.Position, error) {
	pos, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toDomain(pos), nil
}

func (s *PositionService) GetAll(ctx context.Context) ([]*domain.Position, error) {
	positions, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Position, len(positions))
	for i, p := range positions {
		result[i] = s.toDomain(p)
	}
	return result, nil
}

func (s *PositionService) GetByEmployeeID(ctx context.Context, employeeID int64) ([]*domain.Position, error) {
	positions, err := s.repo.GetByEmployeeID(ctx, employeeID)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Position, len(positions))
	for i, p := range positions {
		result[i] = s.toDomain(p)
	}
	return result, nil
}

func (s *PositionService) AddPositionToEmployee(ctx context.Context, employeeID, positionID int64) error {
	_, err := s.repo.GetByID(ctx, positionID)
	if err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			return repository.ErrPositionNotFound
		}
		return err
	}

	_, err = s.emplRepo.GetByID(ctx, employeeID)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return repository.ErrEmployeeNotFound
		}
		return err
	}

	_, err = s.repo.AddPositionToEmployee(ctx, employeeID, positionID)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeePositionExists) {
			return repository.ErrEmployeePositionExists
		}
		return err
	}

	return nil
}

func (s *PositionService) RetireEmployeeFromPosition(ctx context.Context, employeeID, positionID int64) error {
	err := s.repo.RetireEmployeeFromPosition(ctx, employeeID, positionID)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeePositionNotFound) {
			return repository.ErrPositionNotFound
		}
		return err
	}
	return nil
}

func (s *PositionService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *PositionService) toDomain(db *model.DBPosition) *domain.Position {
	return &domain.Position{
		ID:   db.PositionID,
		Name: db.Name,
	}
}
