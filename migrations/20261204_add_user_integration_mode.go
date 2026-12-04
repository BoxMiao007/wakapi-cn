package migrations

import (
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
)

// Adds the per-user integration-mode flag. Users flagged with it are treated as
// integration data spaces (e.g. Timekeep), whose durations are computed per entity
// instead of using a single global "latest heartbeat" state.
// The column is normally added by GORM's AutoMigrate already; this migration is an
// idempotent safety net for databases where auto-migration was disabled or failed silently.
func init() {
	const name = "20261204_add_user_integration_mode"
	f := migrationFunc{
		name: name,
		f: func(db *gorm.DB, cfg *config.Config) error {
			if hasRun(name, db) {
				return nil
			}

			if !db.Migrator().HasColumn(&models.User{}, "IntegrationMode") {
				if err := db.Migrator().AddColumn(&models.User{}, "IntegrationMode"); err != nil {
					return err
				}
			}

			setHasRun(name, db)
			return nil
		},
	}

	registerPostMigration(f)
}
