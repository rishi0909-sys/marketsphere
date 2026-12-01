package database

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/marketsphere/backend/internal/config"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var defaultCategories = []string{
	"Electronics",
	"Home & Garden",
	"Fashion & Apparel",
	"Sports & Outdoors",
	"Books & Media",
	"Collectibles & Art",
	"Toys & Games",
	"Automotive",
}

func Seed(db *gorm.DB, cfg *config.Config) error {
	for _, name := range defaultCategories {
		cat := models.Category{Name: name}
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "name"}},
			DoNothing: true,
		}).Create(&cat).Error; err != nil {
			return err
		}
	}
	slog.Info("seeded default categories", "count", len(defaultCategories))

	if cfg.SeedAdminEmail != "" && cfg.SeedAdminPassword != "" {
		email := strings.ToLower(strings.TrimSpace(cfg.SeedAdminEmail))
		var existing models.User
		err := db.Where("email = ?", email).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			hash, err := utils.HashPassword(cfg.SeedAdminPassword)
			if err != nil {
				return err
			}
			name := cfg.SeedAdminName
			if name == "" {
				name = "Admin"
			}
			admin := models.User{
				Name:         name,
				Email:        email,
				PasswordHash: hash,
				Role:         models.RoleAdmin,
			}
			if err := db.Create(&admin).Error; err != nil {
				return err
			}
			slog.Info("seeded admin account", "email", email)
		} else if err != nil {
			return err
		}
	}

	return nil
}
