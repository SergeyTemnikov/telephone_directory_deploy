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
func TestPositionRepository_Create_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	pos := &model.DBPosition{
		Name: "Senior Developer",
	}

	saved, err := repo.Create(ctx, pos)

	require.NoError(t, err)
	assert.NotZero(t, saved.PositionID)
	assert.Equal(t, "Senior Developer", saved.Name)
}

func TestPositionRepository_Create_DuplicateName(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	_, err := repo.Create(ctx, &model.DBPosition{Name: "Developer"})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &model.DBPosition{Name: "Developer"})

	assert.ErrorIs(t, err, repository.ErrPositionExists)
}

// Get
func TestPositionRepository_GetAll_Empty(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	positions, err := repo.GetAll(ctx)

	require.NoError(t, err)
	assert.Empty(t, positions)
}

func TestPositionRepository_GetAll_WithOrdering(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	_, _ = repo.Create(ctx, &model.DBPosition{Name: "Zebra"})
	_, _ = repo.Create(ctx, &model.DBPosition{Name: "Alpha"})
	_, _ = repo.Create(ctx, &model.DBPosition{Name: "Middle"})

	positions, err := repo.GetAll(ctx)

	require.NoError(t, err)
	assert.Len(t, positions, 3)

	assert.Equal(t, "Alpha", positions[0].Name)
	assert.Equal(t, "Middle", positions[1].Name)
	assert.Equal(t, "Zebra", positions[2].Name)
}

func TestPositionRepository_GetByID_Found(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	created, err := repo.Create(ctx, &model.DBPosition{Name: "Team Lead"})
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, created.PositionID)

	require.NoError(t, err)
	assert.Equal(t, created.PositionID, found.PositionID)
	assert.Equal(t, "Team Lead", found.Name)
}

func TestPositionRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	_, err := repo.GetByID(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrPositionNotFound)
}

// GetByEmployeeID
func TestPositionRepository_GetByEmployeeID_Empty(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "")

	positions, err := repo.GetByEmployeeID(ctx, empl.EmployeeID)

	require.NoError(t, err)
	assert.Empty(t, positions)
}

func TestPositionRepository_GetByEmployeeID_WithPositions(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)
	defer cleanEmployees(ctx, t, pool)

	posRepo := repository.NewPositionRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "")

	pos1, _ := posRepo.Create(ctx, &model.DBPosition{Name: "Developer"})
	pos2, _ := posRepo.Create(ctx, &model.DBPosition{Name: "Team Lead"})
	pos3, _ := posRepo.Create(ctx, &model.DBPosition{Name: "Architect"})

	_, err := posRepo.AddPositionToEmployee(ctx, empl.EmployeeID, pos1.PositionID)
	require.NoError(t, err)
	_, _ = posRepo.AddPositionToEmployee(ctx, empl.EmployeeID, pos3.PositionID)
	_, _ = posRepo.AddPositionToEmployee(ctx, empl.EmployeeID, pos2.PositionID)

	positions, err := posRepo.GetByEmployeeID(ctx, empl.EmployeeID)

	require.NoError(t, err)
	assert.Len(t, positions, 3)

	assert.Equal(t, "Architect", positions[0].Name)
	assert.Equal(t, "Developer", positions[1].Name)
	assert.Equal(t, "Team Lead", positions[2].Name)
}

func TestPositionRepository_GetByEmployeeID_DifferentEmployees(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)
	defer cleanEmployees(ctx, t, pool)

	posRepo := repository.NewPositionRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)

	empl1 := createTestEmployee(ctx, t, pool, deptRepo, "")
	empl2 := createTestEmployee(ctx, t, pool, deptRepo, "")

	pos1, _ := posRepo.Create(ctx, &model.DBPosition{Name: "Developer"})
	pos2, _ := posRepo.Create(ctx, &model.DBPosition{Name: "Manager"})

	_, _ = posRepo.AddPositionToEmployee(ctx, empl1.EmployeeID, pos1.PositionID)
	_, _ = posRepo.AddPositionToEmployee(ctx, empl2.EmployeeID, pos2.PositionID)

	positions1, err := posRepo.GetByEmployeeID(ctx, empl1.EmployeeID)
	require.NoError(t, err)
	assert.Len(t, positions1, 1)
	assert.Equal(t, "Developer", positions1[0].Name)

	positions2, err := posRepo.GetByEmployeeID(ctx, empl2.EmployeeID)
	require.NoError(t, err)
	assert.Len(t, positions2, 1)
	assert.Equal(t, "Manager", positions2[0].Name)
}

// Update
func TestPositionRepository_Update_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	pos, _ := repo.Create(ctx, &model.DBPosition{Name: "Old Title"})

	pos.Name = "New Title"
	err := repo.Update(ctx, pos)

	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, pos.PositionID)
	require.NoError(t, err)
	assert.Equal(t, "New Title", updated.Name)
}

func TestPositionRepository_Update_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	err := repo.Update(ctx, &model.DBPosition{
		PositionID: 99999,
		Name:       "Test",
	})

	assert.ErrorIs(t, err, repository.ErrPositionNotFound)
}

func TestPositionRepository_Update_DuplicateName(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	pos1, _ := repo.Create(ctx, &model.DBPosition{Name: "Alpha"})
	pos2, _ := repo.Create(ctx, &model.DBPosition{Name: "Beta"})

	_ = pos1
	pos2.Name = "Alpha"
	err := repo.Update(ctx, pos2)

	assert.ErrorIs(t, err, repository.ErrPositionExists)
}

// Delete
func TestPositionRepository_Delete_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	pos, _ := repo.Create(ctx, &model.DBPosition{Name: "ToDelete"})

	err := repo.Delete(ctx, pos.PositionID)

	require.NoError(t, err)

	_, err = repo.GetByID(ctx, pos.PositionID)
	assert.ErrorIs(t, err, repository.ErrPositionNotFound)
}

func TestPositionRepository_Delete_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)

	err := repo.Delete(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrPositionNotFound)
}

func TestPositionRepository_Delete_CascadeFromEmployeePositions(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)
	defer cleanEmployees(ctx, t, pool)

	posRepo := repository.NewPositionRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "")

	pos, _ := posRepo.Create(ctx, &model.DBPosition{Name: "ToDelete"})
	_, _ = posRepo.AddPositionToEmployee(ctx, empl.EmployeeID, pos.PositionID)

	positions, _ := posRepo.GetByEmployeeID(ctx, empl.EmployeeID)
	assert.Len(t, positions, 1)

	err := posRepo.Delete(ctx, pos.PositionID)
	require.NoError(t, err)

	positions, _ = posRepo.GetByEmployeeID(ctx, empl.EmployeeID)
	assert.Empty(t, positions)
}

// RetireEmployeeFromPosition
func TestPositionRepository_RetireEmployeeFromPosition_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "")
	pos, _ := repo.Create(ctx, &model.DBPosition{Name: "Developer"})

	_, _ = repo.AddPositionToEmployee(ctx, empl.EmployeeID, pos.PositionID)

	positions, _ := repo.GetByEmployeeID(ctx, empl.EmployeeID)
	assert.Len(t, positions, 1)

	err := repo.RetireEmployeeFromPosition(ctx, empl.EmployeeID, pos.PositionID)

	require.NoError(t, err)

	positions, _ = repo.GetByEmployeeID(ctx, empl.EmployeeID)
	assert.Empty(t, positions)
}

func TestPositionRepository_RetireEmployeeFromPosition_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanPositions(ctx, t, pool)
	defer cleanEmployees(ctx, t, pool)

	repo := repository.NewPositionRepository(pool)
	deptRepo := repository.NewDepartmentRepository(pool)
	empl := createTestEmployee(ctx, t, pool, deptRepo, "")
	pos, _ := repo.Create(ctx, &model.DBPosition{Name: "Developer"})

	err := repo.RetireEmployeeFromPosition(ctx, empl.EmployeeID, pos.PositionID)

	assert.ErrorIs(t, err, repository.ErrEmployeePositionNotFound)
}

func cleanPositions(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `
        TRUNCATE TABLE positions, employee_positions RESTART IDENTITY CASCADE;
    `)
	require.NoError(t, err)
}
