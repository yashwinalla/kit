package honeycomb

import (
	"log"
	"os"
	"time"

	"github.com/hivemindd/kit/env"
	"github.com/hivemindd/kit/honeycomb/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func connectPostgres(connString string) (*gorm.DB, error) {
	newLogger := gormLogger.Default.LogMode(gormLogger.Silent)

	if !env.IsProd() {
		newLogger = gormLogger.New(
			log.New(os.Stdout, "\n", log.LstdFlags), // io writer
			gormLogger.Config{
				SlowThreshold:             time.Second,     // Slow SQL threshold
				LogLevel:                  gormLogger.Info, // Log level
				IgnoreRecordNotFoundError: true,            // Ignore ErrRecordNotFound error for logger
				Colorful:                  false,           // Disable color
			},
		)
	}

	config := &gorm.Config{
		// setup GORM config.
		Logger:         newLogger,
		PrepareStmt:    false,
		TranslateError: true,
	}

	// TIP: there is a way to silence GORM logger. This might be useful in production.
	// Once logger is silenced it will not output executed SQL statements.

	db, err := gorm.Open(postgres.Open(connString), config)
	if err != nil {
		// It is ok to fail here, because database connection is essential for this service to work!
		return nil, err
	}

	rawDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	rawDB.SetMaxIdleConns(1)
	rawDB.SetMaxOpenConns(2)
	rawDB.SetConnMaxLifetime(time.Minute * 5)

	// Run migrations
	err = migrate(db)
	if err != nil {
		return nil, err
	}

	if err := ensureHoneycombNameIndex(db); err != nil {
		return nil, err
	}

	return db, nil
}

func migrate(db *gorm.DB) error {
	entities := []interface{}{
		model.Honeycomb{},
		model.HoneycombHive{},
		model.HoneycombHivePost{},
		model.HoneycombExpertPost{},
	}
	for i := range entities {
		err := migrateModel(db, entities[i])
		if err != nil {
			return err
		}
	}
	return nil
}

func migrateModel(db *gorm.DB, dst any) error {
	return db.Migrator().AutoMigrate(dst)
}

func ensureHoneycombNameIndex(db *gorm.DB) error {
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pg_trgm;").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_honeycomb_name_trgm ON honeycombs USING gin (name gin_trgm_ops);").Error; err != nil {
		return err
	}
	return nil
}
