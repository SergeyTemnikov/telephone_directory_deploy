package repository_test

import (
	"context"
	"phone_directory_api/internal/lib/test/testdb"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Create
func TestEmployeeRepository_Create_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)

	dept := createTestDepartment(ctx, t, deptRepo, "IT")

	empl := &model.DBEmployee{
		DepartmentID: ptr(dept.DepartmentID),
		ManagerID:    nil,
		FullName:     "Иван Иванов",
		Email:        "ivan@test.com",
		Address:      "г. Москва",
		Comment:      "Тест",
	}

	saved, err := repo.Create(ctx, empl)

	require.NoError(t, err)
	assert.NotZero(t, saved.EmployeeID)
	assert.Equal(t, empl.FullName, saved.FullName)
	assert.Equal(t, empl.Email, saved.Email)
	assert.Equal(t, dept.DepartmentID, *saved.DepartmentID)
}

func TestEmployeeRepository_Create_WithManager(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)

	dept := createTestDepartment(ctx, t, deptRepo, "IT")

	manager, err := repo.Create(ctx, &model.DBEmployee{
		DepartmentID: ptr(dept.DepartmentID),
		FullName:     "Анна Петрова",
		Email:        "anna@test.com",
		Address:      "г. Москва",
	})
	require.NoError(t, err)

	empl := &model.DBEmployee{
		DepartmentID: ptr(dept.DepartmentID),
		ManagerID:    ptr(manager.EmployeeID),
		FullName:     "Иван Сидоров",
		Email:        "ivan@test.com",
		Address:      "г. Москва",
	}

	saved, err := repo.Create(ctx, empl)

	require.NoError(t, err)
	assert.Equal(t, manager.EmployeeID, *saved.ManagerID)
}

func TestEmployeeRepository_Create_InvalidDepartment(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)

	_, err := repo.Create(ctx, &model.DBEmployee{
		DepartmentID: ptr(int64(99999)),
		FullName:     "Иван",
		Email:        "ivan@test.com",
		Address:      "г. Москва",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "foreign key constraint")
}

// Get
func TestEmployeeRepository_GetAll_Empty(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)

	empls, err := repo.GetAll(ctx)

	require.NoError(t, err)
	assert.Empty(t, empls)
}

func TestEmployeeRepository_GetAll_WithOrdering(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	dept := createTestDepartment(ctx, t, deptRepo, "IT")

	_, _ = repo.Create(ctx, &model.DBEmployee{DepartmentID: ptr(dept.DepartmentID), FullName: "Zebra", Email: "z@test.com", Address: "A"})
	_, _ = repo.Create(ctx, &model.DBEmployee{DepartmentID: ptr(dept.DepartmentID), FullName: "Alpha", Email: "a@test.com", Address: "A"})
	_, _ = repo.Create(ctx, &model.DBEmployee{DepartmentID: ptr(dept.DepartmentID), FullName: "Middle", Email: "m@test.com", Address: "A"})

	empls, err := repo.GetAll(ctx)

	require.NoError(t, err)
	assert.Len(t, empls, 3)

	assert.Equal(t, "Alpha", empls[0].FullName)
	assert.Equal(t, "Middle", empls[1].FullName)
	assert.Equal(t, "Zebra", empls[2].FullName)
}

func TestEmployeeRepository_GetByID_Found(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	dept := createTestDepartment(ctx, t, deptRepo, "IT")

	created, err := repo.Create(ctx, &model.DBEmployee{
		DepartmentID: ptr(dept.DepartmentID),
		FullName:     "Тест",
		Email:        "test@test.com",
		Address:      "г. Москва",
	})
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, created.EmployeeID)

	require.NoError(t, err)
	assert.Equal(t, created.EmployeeID, found.EmployeeID)
	assert.Equal(t, "Тест", found.FullName)
	assert.Equal(t, dept.DepartmentID, *found.DepartmentID)
}

func TestEmployeeRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)

	_, err := repo.GetByID(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrEmployeeNotFound)
}

// Update
func TestEmployeeRepository_Update_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)

	dept1 := createTestDepartment(ctx, t, deptRepo, "IT")
	dept2 := createTestDepartment(ctx, t, deptRepo, "HR")

	empl, _ := repo.Create(ctx, &model.DBEmployee{
		DepartmentID: ptr(dept1.DepartmentID),
		FullName:     "Old Name",
		Email:        "old@test.com",
		Address:      "Old Address",
	})

	empl.FullName = "New Name"
	empl.Email = "new@test.com"
	empl.DepartmentID = ptr(dept2.DepartmentID)
	empl.Comment = "Updated"

	err := repo.Update(ctx, empl)

	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, empl.EmployeeID)
	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.FullName)
	assert.Equal(t, "new@test.com", updated.Email)
	assert.Equal(t, dept2.DepartmentID, *updated.DepartmentID)
	assert.Equal(t, "Updated", updated.Comment)
}

func TestEmployeeRepository_Update_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)

	err := repo.Update(ctx, &model.DBEmployee{
		EmployeeID: 99999,
		FullName:   "Test",
	})

	assert.ErrorIs(t, err, repository.ErrEmployeeNotFound)
}

// Delete
func TestEmployeeRepository_Delete_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	dept := createTestDepartment(ctx, t, deptRepo, "IT")

	empl, _ := repo.Create(ctx, &model.DBEmployee{
		DepartmentID: ptr(dept.DepartmentID),
		FullName:     "ToDelete",
		Email:        "del@test.com",
		Address:      "A",
	})

	err := repo.Delete(ctx, empl.EmployeeID)

	require.NoError(t, err)

	_, err = repo.GetByID(ctx, empl.EmployeeID)
	assert.ErrorIs(t, err, repository.ErrEmployeeNotFound)
}

func TestEmployeeRepository_Delete_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)

	err := repo.Delete(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrEmployeeNotFound)
}

func TestEmployeeRepository_Delete_CascadePhones(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewEmployeeRepository(pool)
	phoneRepo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	dept := createTestDepartment(ctx, t, deptRepo, "IT")

	empl, _ := repo.Create(ctx, &model.DBEmployee{
		DepartmentID: ptr(dept.DepartmentID),
		FullName:     "WithPhones",
		Email:        "phones@test.com",
		Address:      "A",
	})

	_, _ = phoneRepo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 111-22-33",
	})
	_, _ = phoneRepo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 444-55-66",
	})

	phones, _ := phoneRepo.GetByEmployeeID(ctx, empl.EmployeeID)
	assert.Len(t, phones, 2)

	err := repo.Delete(ctx, empl.EmployeeID)
	require.NoError(t, err)

	phones, _ = phoneRepo.GetByEmployeeID(ctx, empl.EmployeeID)
	assert.Empty(t, phones)
}

func cleanEmployees(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `
        TRUNCATE TABLE employees, employee_positions, employee_phones RESTART IDENTITY CASCADE;
    `)
	require.NoError(t, err)
}

func createTestDepartment(ctx context.Context, t *testing.T, repo repository.DepartmentRepository, name string) *model.DBDepartment {
	dept, err := repo.Create(ctx, &model.DBDepartment{Name: name})
	require.NoError(t, err)
	return dept
}
