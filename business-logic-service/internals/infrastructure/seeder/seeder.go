package seeder

import (
	"log"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
)

// SeedBaseData ensures the base Roles exist in the database and creates the
// initial Admin user when credentials are provided via environment config.
// It is idempotent, so it is executed on every service bootstrap.
func SeedBaseData(gormDB *gorm.DB, adminUsername, adminPassword string) error {
	if err := seedRoles(gormDB); err != nil {
		return err
	}
	return seedAdminUser(gormDB, adminUsername, adminPassword)
}

func seedRoles(gormDB *gorm.DB) error {
	roles := []enums.RoleName{enums.RoleAdmin, enums.RoleTechnician}

	for _, roleName := range roles {
		var count int64
		if err := gormDB.Model(&authmodels.Role{}).Where("role_name = ?", roleName).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			role := &authmodels.Role{
				ID:       uuid.New(),
				RoleName: roleName,
			}
			if err := gormDB.Create(role).Error; err != nil {
				return err
			}
			log.Printf("[Seeder] Created role: %s", roleName)
		}
	}

	return nil
}

func seedAdminUser(gormDB *gorm.DB, adminUsername, adminPassword string) error {
	if adminUsername == "" || adminPassword == "" {
		log.Println("[Seeder] SEED_ADMIN_USERNAME / SEED_ADMIN_PASSWORD not set; skipping initial Admin creation.")
		return nil
	}

	var count int64
	if err := gormDB.Model(&authmodels.User{}).Where("username = ?", adminUsername).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		log.Println("[Seeder] Initial Admin user already exists; skipping.")
		return nil
	}

	var adminRole authmodels.Role
	if err := gormDB.First(&adminRole, "role_name = ?", enums.RoleAdmin).Error; err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	adminUser := &authmodels.User{
		ID:           uuid.New(),
		RoleID:       adminRole.ID,
		Username:     adminUsername,
		FirstName:    "System",
		LastName:     "Administrator",
		PasswordHash: string(hash),
	}
	if err := gormDB.Create(adminUser).Error; err != nil {
		return err
	}

	log.Printf("[Seeder] Created initial Admin user: %s", adminUsername)
	return nil
}
