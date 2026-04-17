package service

import (
	"context"
	"errors"
	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
)

type EmployeeService struct {
	emplRepo  repository.EmployeeRepository
	deptRepo  repository.DepartmentRepository
	posRepo   repository.PositionRepository
	phoneRepo repository.PhoneRepository
}

func NewEmployeeService(emplRepo repository.EmployeeRepository, deptRepo repository.DepartmentRepository,
	posRepo repository.PositionRepository, phoneRepo repository.PhoneRepository) *EmployeeService {
	return &EmployeeService{
		emplRepo:  emplRepo,
		deptRepo:  deptRepo,
		posRepo:   posRepo,
		phoneRepo: phoneRepo,
	}
}

func (s *EmployeeService) Create(ctx context.Context, req dto.CreateEmployeeRequest) (*domain.Employee, error) {
	dbEmpl := &model.DBEmployee{
		DepartmentID: req.DepartmentID,
		ManagerID:    req.ManagerID,
		FullName:     req.FullName,
		Email:        req.Email,
		Address:      req.Address,
		Comment:      req.Comment,
	}

	saved, err := s.emplRepo.Create(ctx, dbEmpl)
	if err != nil {
		return nil, err
	}

	return s.toDomain(saved), nil
}

func (s *EmployeeService) GetByID(ctx context.Context, id int64) (*domain.Employee, error) {
	empl, err := s.emplRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toDomainWithRelations(ctx, empl)
}

func (s *EmployeeService) GetAll(ctx context.Context) ([]*domain.Employee, error) {
	empls, err := s.emplRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	employees := make([]*domain.Employee, len(empls))

	for i, empl := range empls {
		e, err := s.toDomainWithRelations(ctx, empl)
		if err != nil {
			return nil, err
		}
		employees[i] = e
	}

	return employees, nil
}

func (s *EmployeeService) Update(ctx context.Context, id int64, req dto.UpdateEmployeeRequest) (*domain.Employee, error) {
	current, err := s.emplRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.DepartmentID != nil {
		if *req.DepartmentID > 0 {
			_, err := s.deptRepo.GetByID(ctx, *req.DepartmentID)
			if err != nil {
				if errors.Is(err, repository.ErrDepartmentNotFound) {
					return nil, repository.ErrInvalidDepartment
				}
				return nil, err
			}
		}
		current.DepartmentID = req.DepartmentID
	}

	if req.ManagerID != nil {
		if *req.ManagerID > 0 {
			_, err := s.emplRepo.GetByID(ctx, *req.ManagerID)
			if err != nil {
				if errors.Is(err, repository.ErrEmployeeNotFound) {
					return nil, repository.ErrInvalidEmployee
				}
				return nil, err
			}
		}
		if *req.ManagerID == current.EmployeeID {
			return nil, repository.ErrInvalidManagerID
		}
		current.ManagerID = req.ManagerID
	} else {
		current.ManagerID = nil
	}

	if req.FullName != nil {
		current.FullName = *req.FullName
	}
	if req.Email != nil {
		current.Email = *req.Email
	}
	if req.Address != nil {
		current.Address = *req.Address
	}
	if req.Comment != nil {
		current.Comment = *req.Comment
	}

	if err := s.emplRepo.Update(ctx, current); err != nil {
		return nil, err
	}

	return s.toDomainWithRelations(ctx, current)
}

func (s *EmployeeService) Delete(ctx context.Context, id int64) error {
	return s.emplRepo.Delete(ctx, id)
}

func (s *EmployeeService) toDomain(db *model.DBEmployee) *domain.Employee {
	empl := &domain.Employee{
		ID:           db.EmployeeID,
		DepartmentID: db.DepartmentID,
		ManagerID:    db.ManagerID,
		FullName:     db.FullName,
		Email:        db.Email,
		Address:      db.Address,
		Comment:      db.Comment,
		Positions:    make([]domain.Position, 0),
		Phones:       make([]domain.Phone, 0),
	}

	return empl
}

func (s *EmployeeService) toDomainPositions(positions []*model.DBPosition) []domain.Position {
	var domainPositions []domain.Position
	for _, p := range positions {
		domainPositions = append(domainPositions, domain.Position{
			ID:   p.PositionID,
			Name: p.Name,
		})
	}

	return domainPositions
}

func (s *EmployeeService) toDomainPhones(phones []*model.DBPhone) []domain.Phone {
	var domainPhones []domain.Phone
	for _, p := range phones {
		domainPhones = append(domainPhones, domain.Phone{
			ID:          p.EmployeePhoneID,
			EmployeeID:  p.EmployeeID,
			PhoneNumber: p.PhoneNumber,
		})
	}

	return domainPhones
}

func (s *EmployeeService) toDomainWithRelations(ctx context.Context, db *model.DBEmployee) (*domain.Employee, error) {
	empl := s.toDomain(db)

	positions, err := s.posRepo.GetByEmployeeID(ctx, db.EmployeeID)
	if err == nil {
		empl.Positions = s.toDomainPositions(positions)
	}

	phones, err := s.phoneRepo.GetByEmployeeID(ctx, db.EmployeeID)
	if err == nil {
		empl.Phones = s.toDomainPhones(phones)
	}

	return empl, nil
}
