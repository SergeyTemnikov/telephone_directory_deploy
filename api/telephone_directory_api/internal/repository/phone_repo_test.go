package repository_test

import (
	"context"
	"fmt"
	"phone_directory_api/internal/lib/test/testdb"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Create
func TestPhoneRepository_Create_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	phone := &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 123-45-67",
	}

	saved, err := repo.Create(ctx, phone)

	require.NoError(t, err)
	assert.NotZero(t, saved.EmployeePhoneID)
	assert.Equal(t, empl.EmployeeID, saved.EmployeeID)
	assert.Equal(t, "+7 (999) 123-45-67", saved.PhoneNumber)
}

func TestPhoneRepository_Create_DuplicatePhoneForSameEmployee(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	_, err := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 111-22-33",
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 111-22-33", // Дубликат
	})

	assert.ErrorIs(t, err, repository.ErrPhoneExists)
}

func TestPhoneRepository_Create_SamePhoneForDifferentEmployees(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)

	empl1 := createTestEmployee(ctx, t, pool, deptRepo, "empl1@test.com")
	empl2 := createTestEmployee(ctx, t, pool, deptRepo, "empl2@test.com")

	_, err := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl1.EmployeeID,
		PhoneNumber: "+7 (999) 000-00-00",
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl2.EmployeeID,
		PhoneNumber: "+7 (999) 000-00-00",
	})

	assert.NoError(t, err)
}

func TestPhoneRepository_Create_InvalidEmployee(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)

	_, err := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  99999,
		PhoneNumber: "+7 (999) 123-45-67",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "foreign key constraint")
}

// GetByID
func TestPhoneRepository_GetByID_Found(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	created, err := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 111-22-33",
	})
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, created.EmployeePhoneID)

	require.NoError(t, err)
	assert.Equal(t, created.EmployeePhoneID, found.EmployeePhoneID)
	assert.Equal(t, empl.EmployeeID, found.EmployeeID)
	assert.Equal(t, "+7 (999) 111-22-33", found.PhoneNumber)
}

func TestPhoneRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)

	_, err := repo.GetByID(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrPhoneNotFound)
}

// GetByEmployeeID
func TestPhoneRepository_GetByEmployeeID_Empty(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	phones, err := repo.GetByEmployeeID(ctx, empl.EmployeeID)

	require.NoError(t, err)
	assert.Empty(t, phones)
}

func TestPhoneRepository_GetByEmployeeID_WithOrdering(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	_, _ = repo.Create(ctx, &model.DBPhone{EmployeeID: empl.EmployeeID, PhoneNumber: "+7 (999) 333-33-33"})
	_, _ = repo.Create(ctx, &model.DBPhone{EmployeeID: empl.EmployeeID, PhoneNumber: "+7 (999) 111-11-11"})
	_, _ = repo.Create(ctx, &model.DBPhone{EmployeeID: empl.EmployeeID, PhoneNumber: "+7 (999) 222-22-22"})

	phones, err := repo.GetByEmployeeID(ctx, empl.EmployeeID)

	require.NoError(t, err)
	assert.Len(t, phones, 3)

	assert.Equal(t, "+7 (999) 111-11-11", phones[0].PhoneNumber)
	assert.Equal(t, "+7 (999) 222-22-22", phones[1].PhoneNumber)
	assert.Equal(t, "+7 (999) 333-33-33", phones[2].PhoneNumber)
}

// Update
func TestPhoneRepository_Update_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	phone, _ := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 111-22-33",
	})

	phone.PhoneNumber = "+7 (999) 999-88-77"
	err := repo.Update(ctx, phone)

	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, phone.EmployeePhoneID)
	require.NoError(t, err)
	assert.Equal(t, "+7 (999) 999-88-77", updated.PhoneNumber)
}

func TestPhoneRepository_Update_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)

	err := repo.Update(ctx, &model.DBPhone{
		EmployeePhoneID: 99999,
		PhoneNumber:     "+7 (999) 000-00-00",
	})

	assert.ErrorIs(t, err, repository.ErrPhoneNotFound)
}

func TestPhoneRepository_Update_DuplicatePhone(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	phone1, _ := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 111-11-11",
	})
	_, _ = repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 222-22-22",
	})

	phone1.PhoneNumber = "+7 (999) 222-22-22"
	err := repo.Update(ctx, phone1)

	assert.ErrorIs(t, err, repository.ErrPhoneExists)
}

// Delete
func TestPhoneRepository_Delete_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "empl@test.com")

	phone, _ := repo.Create(ctx, &model.DBPhone{
		EmployeeID:  empl.EmployeeID,
		PhoneNumber: "+7 (999) 123-45-67",
	})

	err := repo.Delete(ctx, phone.EmployeePhoneID)

	require.NoError(t, err)

	_, err = repo.GetByID(ctx, phone.EmployeePhoneID)
	assert.ErrorIs(t, err, repository.ErrPhoneNotFound)
}

func TestPhoneRepository_Delete_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPhones(ctx, t, pool)

	repo := repository.NewPhoneRepository(pool)

	err := repo.Delete(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrPhoneNotFound)
}

func cleanPhones(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `TRUNCATE TABLE employee_phones RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

func createTestEmployee(ctx context.Context, t *testing.T, pool *pgxpool.Pool, deptRepo repository.DepartmentRepository, email string) *model.DBEmployee {
	deptName := fmt.Sprintf("TestDept_%s_%d", email, time.Now().UnixNano())

	dept, err := deptRepo.Create(ctx, &model.DBDepartment{Name: deptName})
	require.NoError(t, err)

	emplRepo := repository.NewEmployeeRepository(pool)
	empl, err := emplRepo.Create(ctx, &model.DBEmployee{
		DepartmentID: &dept.DepartmentID,
		FullName:     "Test Employee",
		Email:        email,
		Address:      "Test Address",
	})
	require.NoError(t, err)

	return empl
}
