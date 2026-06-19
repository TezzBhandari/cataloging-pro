package repository

import (
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	UniqueViolationCode = "23505"
	ForeignKeyCode      = "23503"
)

func IsForeignKeyViolation(err error) bool {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.Code == ForeignKeyCode
	}
	return false
}

func IsUniqueConstraintError(err error, indexName []string) bool {
	unique := false
	if pqErr, ok := err.(*pgconn.PgError); ok && pqErr.Code == UniqueViolationCode {
		unique = true
	}

	field := false
	for _, contain := range indexName {
		if strings.Contains(err.Error(), contain) {
			field = true
			break
		}
	}

	return unique && field
}

func GetConstraintName(err error) string {
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return pgErr.ConstraintName
	}
	return ""
}
