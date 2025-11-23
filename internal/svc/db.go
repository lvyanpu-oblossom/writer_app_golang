package svc

import (
	"database/sql"
	"fmt"
	"time"
	"writer_service_golang/internal/config"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/mysqldialect"
)

func initDB(conf config.MySQLConfig) (*bun.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.Database,
	)

	sqldb, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Set connection pool parameters
	sqldb.SetMaxOpenConns(conf.MaxOpenConns)
	sqldb.SetMaxIdleConns(conf.MaxIdleConns)
	sqldb.SetConnMaxLifetime(time.Duration(conf.ConnMaxLifetime) * time.Second)

	db := bun.NewDB(sqldb, mysqldialect.New())
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	// db.AddQueryHook(dblog.NewQueryHook(dblog.WithVerbose(true))) // Enable verbose logging

	return db, nil
}
