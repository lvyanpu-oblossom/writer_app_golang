package util

import (
	"database/sql"
	"errors"

	_ "github.com/go-sql-driver/mysql"
)

var ErrNotFound = errors.New("sql: no rows in result set")

func ParseDBQueryError(err error) error {
	if isQueryError(err) {
		return err
	}
	return nil
}

func isQueryError(err error) bool {
	if err == nil || errors.Is(err, sql.ErrNoRows) {
		return false
	}
	return true
}
