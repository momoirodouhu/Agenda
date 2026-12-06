package schemas

import (
	"context"
	"log/slog"

	"github.com/momoirodouhu/Agenda/apps/api/migrations"
	"gorm.io/gorm"
)

// Migrate applies the migrations and then the boot data steps. The tests build
// their schemas through it, so they run exactly the SQL production runs.
func Migrate(db *gorm.DB) error {
	return MigrateWithLogger(context.Background(), db, slog.Default())
}

// MigrateWithLogger applies the ordered migrations under migrations/.
func MigrateWithLogger(ctx context.Context, db *gorm.DB, logger *slog.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return migrations.Up(ctx, migrations.Config(sqlDB, logger))
}
