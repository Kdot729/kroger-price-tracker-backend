package database

import (
	"database/sql"
	"fmt"

	coreModuleType "go-core-module/types"

	_ "github.com/lib/pq"
)

type CategoryUPC struct {
	Category  string
	TargetUPC string
}

func LoadCategoryUPCs(database *sql.DB, productWatchlistTable string) (coreModuleType.StringSetMap, error) {
	query := fmt.Sprintf(`
		SELECT category, target_upc
		FROM %s
	`, productWatchlistTable)

	rows, err := database.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(coreModuleType.StringSetMap)

	for rows.Next() {
		var categoryUPC CategoryUPC

		if err := rows.Scan(
			&categoryUPC.Category,
			&categoryUPC.TargetUPC,
		); err != nil {
			return nil, err
		}

		if _, exists := result[categoryUPC.Category]; !exists {
			result[categoryUPC.Category] = make(coreModuleType.StringSet)
		}

		result[categoryUPC.Category][categoryUPC.TargetUPC] = struct{}{}
	}

	return result, rows.Err()
}
