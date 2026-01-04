package postgres

import (
	"database/sql"
	"eventBooker/config"

	"github.com/wb-go/wbf/dbpg"
)

func NewPostgresStorage(cfg config.DatabaseConfig) (*sql.DB, error) {
	opts := &dbpg.Options{
		MaxOpenConns:    cfg.MaxOpenConns,
		MaxIdleConns:    cfg.MaxIdleConns,
		ConnMaxLifetime: cfg.ConnMaxLifetime,
	}

	db, err := dbpg.New(cfg.DSN, cfg.SlavesDSN, opts)
	if err != nil {
		return nil, err
	}

	return db.Master, nil

}
