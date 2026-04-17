package repository_test

import (
	"context"
	"phone_directory_api/internal/lib/test/testdb"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Create
func TestDepartmentRepository_Create_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	dept := &model.DBDepartment{
		Name:               "IT",
		ParentDepartmentID: nil,
	}

	saved, err := repo.Create(ctx, dept)

	require.NoError(t, err)
	assert.NotZero(t, saved.DepartmentID)
	assert.Equal(t, "IT", saved.Name)
	assert.Nil(t, saved.ParentDepartmentID)

	found, err := repo.GetByID(ctx, saved.DepartmentID)
	require.NoError(t, err)
	assert.Equal(t, saved.DepartmentID, found.DepartmentID)
	assert.Equal(t, "IT", found.Name)
}

func TestDepartmentRepository_Create_WithParent(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	parent := &model.DBDepartment{Name: "Company"}
	parent, err := repo.Create(ctx, parent)
	require.NoError(t, err)

	child := &model.DBDepartment{
		Name:               "IT",
		ParentDepartmentID: ptr(int64(parent.DepartmentID)),
	}
	saved, err := repo.Create(ctx, child)

	require.NoError(t, err)
	assert.NotZero(t, saved.DepartmentID)
	assert.Equal(t, parent.DepartmentID, *saved.ParentDepartmentID)
}

func TestDepartmentRepository_Create_DuplicateName(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	_, err := repo.Create(ctx, &model.DBDepartment{Name: "IT"})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &model.DBDepartment{Name: "IT"})

	assert.ErrorIs(t, err, repository.ErrDepartmentExists)
}

// GetByID
func TestDepartmentRepository_GetByID_Found(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	created, err := repo.Create(ctx, &model.DBDepartment{
		Name: "HR",
	})
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, created.DepartmentID)

	require.NoError(t, err)
	assert.Equal(t, created.DepartmentID, found.DepartmentID)
	assert.Equal(t, "HR", found.Name)
	assert.Nil(t, found.ParentDepartmentID)
}

func TestDepartmentRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	_, err := repo.GetByID(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrDepartmentNotFound)
}

// GetALL
func TestDepartmentRepository_GetAll_Empty(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	depts, err := repo.GetAll(ctx)

	require.NoError(t, err)
	assert.Empty(t, depts)
}

func TestDepartmentRepository_GetAll_WithOrdering(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	_, _ = repo.Create(ctx, &model.DBDepartment{Name: "Zebra"})
	_, _ = repo.Create(ctx, &model.DBDepartment{Name: "Alpha"})
	_, _ = repo.Create(ctx, &model.DBDepartment{Name: "Middle"})

	depts, err := repo.GetAll(ctx)

	require.NoError(t, err)
	assert.Len(t, depts, 3)

	assert.Equal(t, "Alpha", depts[0].Name)
	assert.Equal(t, "Middle", depts[1].Name)
	assert.Equal(t, "Zebra", depts[2].Name)
}

// GetChild
func TestDepartmentRepository_GetChild_NoChild(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	parent, _ := repo.Create(ctx, &model.DBDepartment{Name: "Parent"})

	_, err := repo.GetChild(ctx, parent.DepartmentID)

	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestDepartmentRepository_GetChild_OneChild(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	parent, _ := repo.Create(ctx, &model.DBDepartment{Name: "Parent"})
	expectedChild, _ := repo.Create(ctx, &model.DBDepartment{
		Name:               "Child",
		ParentDepartmentID: ptr(parent.DepartmentID),
	})

	child, err := repo.GetChild(ctx, parent.DepartmentID)

	require.NoError(t, err)
	assert.Equal(t, expectedChild.DepartmentID, child.DepartmentID)
	assert.Equal(t, "Child", child.Name)
}

func TestDepartmentRepository_GetChild_MultipleChildren_Error(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	parent, _ := repo.Create(ctx, &model.DBDepartment{Name: "Parent"})
	_, _ = repo.Create(ctx, &model.DBDepartment{
		Name:               "Child1",
		ParentDepartmentID: ptr(parent.DepartmentID),
	})
	_, _ = repo.Create(ctx, &model.DBDepartment{
		Name:               "Child2",
		ParentDepartmentID: ptr(parent.DepartmentID),
	})

	_, err := repo.GetChild(ctx, parent.DepartmentID)

	assert.ErrorIs(t, err, repository.ErrDepartmentHasMultipleChildren)
}

// HasChildren
func TestDepartmentRepository_HasChildren(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	noChildren, _ := repo.Create(ctx, &model.DBDepartment{Name: "Empty"})
	hasChildren, _ := repo.Create(ctx, &model.DBDepartment{Name: "Parent"})
	_, _ = repo.Create(ctx, &model.DBDepartment{
		Name:               "Child",
		ParentDepartmentID: ptr(hasChildren.DepartmentID),
	})

	result, err := repo.HasChildren(ctx, noChildren.DepartmentID)
	require.NoError(t, err)
	assert.False(t, result)

	result, err = repo.HasChildren(ctx, hasChildren.DepartmentID)
	require.NoError(t, err)
	assert.True(t, result)
}

// Update
func TestDepartmentRepository_Update_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	dept, _ := repo.Create(ctx, &model.DBDepartment{Name: "OldName"})

	dept.Name = "NewName"
	newParent, _ := repo.Create(ctx, &model.DBDepartment{Name: "Parent"})
	dept.ParentDepartmentID = ptr(newParent.DepartmentID)

	err := repo.Update(ctx, dept)

	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, dept.DepartmentID)
	require.NoError(t, err)
	assert.Equal(t, "NewName", updated.Name)
	assert.Equal(t, newParent.DepartmentID, *updated.ParentDepartmentID)
}

func TestDepartmentRepository_Update_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	err := repo.Update(ctx, &model.DBDepartment{
		DepartmentID: 99999,
		Name:         "Test",
	})

	assert.ErrorIs(t, err, repository.ErrDepartmentNotFound)
}

func TestDepartmentRepository_Update_DuplicateName(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	_, _ = repo.Create(ctx, &model.DBDepartment{Name: "Alpha"})
	beta, _ := repo.Create(ctx, &model.DBDepartment{Name: "Beta"})

	beta.Name = "Alpha"
	err := repo.Update(ctx, beta)

	assert.ErrorIs(t, err, repository.ErrDepartmentExists)
}

// Delete
func TestDepartmentRepository_Delete_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	dept, _ := repo.Create(ctx, &model.DBDepartment{Name: "ToDelete"})
	err := repo.Delete(ctx, dept.DepartmentID)

	require.NoError(t, err)

	_, err = repo.GetByID(ctx, dept.DepartmentID)
	assert.ErrorIs(t, err, repository.ErrDepartmentNotFound)
}

func TestDepartmentRepository_Delete_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	err := repo.Delete(ctx, 99999)
	assert.ErrorIs(t, err, repository.ErrDepartmentNotFound)
}

func TestDepartmentRepository_Delete_HasEmployees(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	dept, _ := repo.Create(ctx, &model.DBDepartment{Name: "WithEmployees"})

	_, err := pool.Exec(ctx, `
        INSERT INTO employees (department_id, full_name, email, address)
        VALUES ($1, 'Test Employee', 'test@example.com', 'Test Address')
    `, dept.DepartmentID)
	require.NoError(t, err)

	err = repo.Delete(ctx, dept.DepartmentID)

	assert.ErrorIs(t, err, repository.ErrDepartmentHasEmployees)
}

func TestDepartmentRepository_Delete_HasChildren(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanDepartments(ctx, t, pool)

	repo := repository.NewDepartmentRepository(pool)

	parent, _ := repo.Create(ctx, &model.DBDepartment{Name: "Parent"})
	_, _ = repo.Create(ctx, &model.DBDepartment{
		Name:               "Child",
		ParentDepartmentID: ptr(parent.DepartmentID),
	})

	err := repo.Delete(ctx, parent.DepartmentID)

	assert.ErrorIs(t, err, repository.ErrDepartmentHasChildren)
}

func cleanDepartments(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `
        TRUNCATE TABLE departments RESTART IDENTITY CASCADE;
    `)
	require.NoError(t, err)
}

func ptr[T any](v T) *T {
	return &v
}
