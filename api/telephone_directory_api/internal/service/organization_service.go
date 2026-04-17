package service

import (
	"context"
	"fmt"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
	"time"
)

type OrganizationService struct {
	deptRepo  repository.DepartmentRepository
	emplRepo  repository.EmployeeRepository
	posRepo   repository.PositionRepository
	phoneRepo repository.PhoneRepository
}

func NewOrganizationService(
	deptRepo repository.DepartmentRepository,
	emplRepo repository.EmployeeRepository,
	posRepo repository.PositionRepository,
	phoneRepo repository.PhoneRepository,
) *OrganizationService {
	return &OrganizationService{
		deptRepo:  deptRepo,
		emplRepo:  emplRepo,
		posRepo:   posRepo,
		phoneRepo: phoneRepo,
	}
}

func (s *OrganizationService) GetOrganizationTree(ctx context.Context) (*dto.OrganizationTreeResponse, error) {
	depts, err := s.deptRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get departments: %w", err)
	}

	empls, err := s.emplRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get employees: %w", err)
	}

	deptDTOs := make([]dto.DepartmentFlatDTO, 0, len(depts))
	deptMap := make(map[int64]*dto.DepartmentFlatDTO, len(depts))

	for _, d := range depts {
		level := s.calculateDepartmentLevel(ctx, d)
		deptDTO := dto.DepartmentFlatDTO{
			ID:                 d.DepartmentID,
			Name:               d.Name,
			ParentDepartmentID: d.ParentDepartmentID,
			Level:              level,
		}
		deptDTOs = append(deptDTOs, deptDTO)
		deptMap[d.DepartmentID] = &deptDTO
	}

	employeeDTOs := make([]dto.EmployeeFullDTO, 0, len(empls))

	for _, e := range empls {
		positions, _ := s.posRepo.GetByEmployeeID(ctx, e.EmployeeID)
		positionDTOs := make([]dto.PositionDTO, 0, len(positions))
		for _, p := range positions {
			positionDTOs = append(positionDTOs, dto.PositionDTO{
				ID:   p.PositionID,
				Name: p.Name,
			})
		}

		phones, _ := s.phoneRepo.GetByEmployeeID(ctx, e.EmployeeID)
		phoneDTOs := make([]dto.PhoneDTO, 0, len(phones))
		for _, ph := range phones {
			phoneDTOs = append(phoneDTOs, dto.PhoneDTO{
				ID:          ph.EmployeePhoneID,
				PhoneNumber: ph.PhoneNumber,
			})
		}

		employeeDTOs = append(employeeDTOs, dto.EmployeeFullDTO{
			ID:           e.EmployeeID,
			DepartmentID: e.DepartmentID,
			ManagerID:    e.ManagerID,
			FullName:     e.FullName,
			Email:        e.Email,
			Address:      e.Address,
			Comment:      e.Comment,
			Positions:    positionDTOs,
			Phones:       phoneDTOs,
		})
	}

	var rootDeptID int64
	for _, d := range depts {
		if d.ParentDepartmentID == nil || *d.ParentDepartmentID == 0 {
			rootDeptID = d.DepartmentID
			break
		}
	}

	return &dto.OrganizationTreeResponse{
		Meta: dto.OrganizationMeta{
			RootDepartmentID: rootDeptID,
			TotalDepartments: len(deptDTOs),
			TotalEmployees:   len(employeeDTOs),
			GeneratedAt:      time.Now().Format(time.RFC3339),
		},
		Departments: deptDTOs,
		Employees:   employeeDTOs,
	}, nil
}

func (s *OrganizationService) calculateDepartmentLevel(ctx context.Context, dept *model.DBDepartment) int {
	if dept.ParentDepartmentID == nil || *dept.ParentDepartmentID == 0 {
		return 0
	}

	level := 0
	currentID := dept.ParentDepartmentID

	for currentID != nil && *currentID > 0 {
		parent, err := s.deptRepo.GetByID(ctx, *currentID)
		if err != nil || parent.ParentDepartmentID == nil {
			break
		}
		level++
		currentID = parent.ParentDepartmentID
	}

	return level
}
