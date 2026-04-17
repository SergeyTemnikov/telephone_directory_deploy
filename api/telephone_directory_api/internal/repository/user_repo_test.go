package repository_test

import (
	"context"
	"phone_directory_api/internal/lib/test/testdb"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Create
func TestUserRepository_Create_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user := &model.DBUser{
		Email:           "test@example.com",
		PasswordHash:    ptr(fakeHash("password123")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	}

	saved, err := repo.Create(ctx, user)

	require.NoError(t, err)
	assert.NotZero(t, saved.UserID)
	assert.Equal(t, "test@example.com", saved.Email)
	if saved.PasswordHash != nil {
		assert.Equal(t, fakeHash("password123"), *saved.PasswordHash)
	} else {
		t.Error("PasswordHash is nil")
	}
	assert.True(t, saved.ActiveStatus)
}

func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	_, err := repo.Create(ctx, &model.DBUser{
		Email:           "dup@example.com",
		PasswordHash:    ptr(fakeHash("pass1")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &model.DBUser{
		Email:           "dup@example.com",
		PasswordHash:    ptr(fakeHash("pass2")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})

	assert.ErrorIs(t, err, repository.ErrUserExists)
}

// Get
func TestUserRepository_GetByID_Found(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	created, err := repo.Create(ctx, &model.DBUser{
		Email:           "find@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, created.UserID)

	require.NoError(t, err)
	assert.Equal(t, created.UserID, found.UserID)
	assert.Equal(t, "find@example.com", found.Email)
	assert.True(t, found.ActiveStatus)
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	_, err := repo.GetByID(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserRepository_GetByEmail_Found(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	created, err := repo.Create(ctx, &model.DBUser{
		Email:           "byemail@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    false,
	})
	require.NoError(t, err)

	found, err := repo.GetByEmail(ctx, "byemail@example.com")

	require.NoError(t, err)
	assert.Equal(t, created.UserID, found.UserID)
	assert.Equal(t, "byemail@example.com", found.Email)
	assert.False(t, found.ActiveStatus)
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	_, err := repo.GetByEmail(ctx, "notfound@example.com")

	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

// Update
func TestUserRepository_Update_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "old@example.com",
		PasswordHash:    ptr(fakeHash("oldpass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})

	user.Email = "new@example.com"
	user.PasswordHash = ptr(fakeHash("newpass"))
	user.EndDateOfAccess = time.Now().AddDate(2, 0, 0)
	user.ActiveStatus = false

	err := repo.Update(ctx, user)

	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, user.UserID)
	require.NoError(t, err)
	assert.Equal(t, "new@example.com", updated.Email)
	if updated.PasswordHash != nil {
		assert.Equal(t, fakeHash("newpass"), *updated.PasswordHash)
	} else {
		t.Error("PasswordHash is nil")
	}
	assert.False(t, updated.ActiveStatus)
}

func TestUserRepository_Update_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	err := repo.Update(ctx, &model.DBUser{
		UserID: 99999,
		Email:  "test@example.com",
	})

	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserRepository_Update_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user1, _ := repo.Create(ctx, &model.DBUser{
		Email:           "first@example.com",
		PasswordHash:    ptr(fakeHash("pass1")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	user2, _ := repo.Create(ctx, &model.DBUser{
		Email:           "second@example.com",
		PasswordHash:    ptr(fakeHash("pass2")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})

	_ = user1
	user2.Email = "first@example.com"
	err := repo.Update(ctx, user2)

	assert.ErrorIs(t, err, repository.ErrUserExists)
}

// Delete
func TestUserRepository_Delete_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "todelete@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})

	err := repo.Delete(ctx, user.UserID)

	require.NoError(t, err)

	_, err = repo.GetByID(ctx, user.UserID)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserRepository_Delete_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	err := repo.Delete(ctx, 99999)

	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserRepository_Delete_WithRoles_Cascade(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "withroles@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	roleID := createTestRole(ctx, t, pool, "ADMIN")

	err := repo.AssignRole(ctx, user.UserID, roleID)
	require.NoError(t, err)

	roles, _ := repo.GetRoles(ctx, user.UserID)
	assert.Len(t, roles, 1)

	err = repo.Delete(ctx, user.UserID)
	require.NoError(t, err)

	roles, err = repo.GetRoles(ctx, user.UserID)

	if err == nil {
		assert.Empty(t, roles)
	}
}

// Roles
func TestUserRepository_GetRoles_Empty(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "noroles@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})

	roles, err := repo.GetRoles(ctx, user.UserID)

	require.NoError(t, err)
	assert.Empty(t, roles)
}

func TestUserRepository_AssignRole_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "assign@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	roleID := createTestRole(ctx, t, pool, "MANAGER")

	err := repo.AssignRole(ctx, user.UserID, roleID)

	require.NoError(t, err)

	roles, err := repo.GetRoles(ctx, user.UserID)
	require.NoError(t, err)
	assert.Len(t, roles, 1)
	assert.Equal(t, "MANAGER", roles[0].Name)
}

func TestUserRepository_AssignRole_Duplicate(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "dupassign@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	roleID := createTestRole(ctx, t, pool, "USER")

	err := repo.AssignRole(ctx, user.UserID, roleID)
	require.NoError(t, err)

	err = repo.AssignRole(ctx, user.UserID, roleID)

	assert.ErrorIs(t, err, repository.ErrRoleAlreadyAssigned)
}

func TestUserRepository_AssignRole_InvalidUser(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)
	roleID := createTestRole(ctx, t, pool, "TEST")

	err := repo.AssignRole(ctx, 99999, roleID)

	assert.ErrorIs(t, err, repository.ErrInvalidUserOrRole)
}

func TestUserRepository_RemoveRole_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "remove@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	roleID := createTestRole(ctx, t, pool, "TEMP")

	_ = repo.AssignRole(ctx, user.UserID, roleID)

	roles, _ := repo.GetRoles(ctx, user.UserID)
	assert.Len(t, roles, 1)

	err := repo.RemoveRole(ctx, user.UserID, roleID)

	require.NoError(t, err)

	roles, _ = repo.GetRoles(ctx, user.UserID)
	assert.Empty(t, roles)
}

func TestUserRepository_RemoveRole_NotAssigned(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "norole@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})
	roleID := createTestRole(ctx, t, pool, "NOTASSIGNED")

	err := repo.RemoveRole(ctx, user.UserID, roleID)

	assert.ErrorIs(t, err, repository.ErrRoleNotAssigned)
}

// Status
func TestUserRepository_SetActiveStatus_Success(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	user, _ := repo.Create(ctx, &model.DBUser{
		Email:           "status@example.com",
		PasswordHash:    ptr(fakeHash("pass")),
		EndDateOfAccess: time.Now().AddDate(1, 0, 0),
		ActiveStatus:    true,
	})

	err := repo.SetActiveStatus(ctx, user.UserID, false)

	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, user.UserID)
	require.NoError(t, err)
	assert.False(t, updated.ActiveStatus)
}

func TestUserRepository_SetActiveStatus_NotFound(t *testing.T) {
	ctx := context.Background()
	pool, cleanup := testdb.SetupTestDB(ctx, t)
	defer cleanup()
	defer cleanUsers(ctx, t, pool)

	repo := repository.NewUserRepository(pool)

	err := repo.SetActiveStatus(ctx, 99999, false)

	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func cleanUsers(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `
        TRUNCATE TABLE users, user_roles, roles RESTART IDENTITY CASCADE;
    `)
	require.NoError(t, err)
}

func createTestRole(ctx context.Context, t *testing.T, pool *pgxpool.Pool, name string) int64 {
	query := `INSERT INTO roles (name) VALUES ($1) ON CONFLICT (name) DO NOTHING RETURNING role_id`
	var roleID int64
	err := pool.QueryRow(ctx, query, name).Scan(&roleID)

	if err == pgx.ErrNoRows {
		err = pool.QueryRow(ctx, `SELECT role_id FROM roles WHERE name = $1`, name).Scan(&roleID)
		require.NoError(t, err, "Failed to fetch existing role")
	} else {
		require.NoError(t, err, "Failed to create role")
	}

	return roleID
}

func fakeHash(password string) string {
	return "fake_hash_" + password
}
