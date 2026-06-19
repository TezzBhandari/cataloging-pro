package utils

import "fmt"

func GetForiengKeyConstaintName(table, column string) string {
	return fmt.Sprintf("%s_%s_fkey", table, column)
}
