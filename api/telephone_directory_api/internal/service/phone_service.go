package service

import (
	"context"
	"errors"
	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
)

type PhoneService struct {
	phoneRepo repository.PhoneRepository
	emplRepo  repository.EmployeeRepository
}

func NewPhoneService(phoneRepo repository.PhoneRepository, emplRepo repository.EmployeeRepository) *PhoneService {
	return &PhoneService{phoneRepo: phoneRepo, emplRepo: emplRepo}
}

func (s *PhoneService) Create(ctx context.Context, req dto.CreatePhoneRequest) (*domain.Phone, error) {
	_, err := s.emplRepo.GetByID(ctx, req.EmployeeID)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return nil, repository.ErrInvalidEmployee
		}
		return nil, err
	}

	dbPhone := &model.DBPhone{
		EmployeeID:  req.EmployeeID,
		PhoneNumber: req.PhoneNumber,
	}

	saved, err := s.phoneRepo.Create(ctx, dbPhone)
	if err != nil {
		return nil, err
	}

	return s.toDomain(saved), nil
}

func (s *PhoneService) GetByID(ctx context.Context, id int64) (*domain.Phone, error) {
	phone, err := s.phoneRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toDomain(phone), nil
}

func (s *PhoneService) GetByEmployeeID(ctx context.Context, employeeID int64) ([]*domain.Phone, error) {
	phones, err := s.phoneRepo.GetByEmployeeID(ctx, employeeID)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Phone, len(phones))
	for i, p := range phones {
		result[i] = s.toDomain(p)
	}
	return result, nil
}

func (s *PhoneService) Update(ctx context.Context, id int64, req dto.UpdatePhoneRequest) (*domain.Phone, error) {
	current, err := s.phoneRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.PhoneNumber != nil {
		if *req.PhoneNumber == "" {
			return nil, errors.New("phone number cannot be empty")
		}
		current.PhoneNumber = *req.PhoneNumber
	}

	if err := s.phoneRepo.Update(ctx, current); err != nil {
		return nil, err
	}

	return s.toDomain(current), nil
}

func (s *PhoneService) Delete(ctx context.Context, id int64) error {
	return s.phoneRepo.Delete(ctx, id)
}

func (s *PhoneService) toDomain(db *model.DBPhone) *domain.Phone {
	return &domain.Phone{
		ID:          db.EmployeePhoneID,
		EmployeeID:  db.EmployeeID,
		PhoneNumber: db.PhoneNumber,
	}
}

func (s *PhoneService) ToResponse(phone *domain.Phone) dto.PhoneResponse {
	return dto.PhoneResponse{
		ID:          phone.ID,
		PhoneNumber: phone.PhoneNumber,
	}
}
