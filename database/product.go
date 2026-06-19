package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	krogerPriceTrackerModel "kroger-price-tracker-backend/model"
)

func InsertProducts(
	ctx context.Context,
	database *pgxpool.Pool,
	tableName string,
	productRows krogerPriceTrackerModel.ProductRows,
) error {

	if len(productRows) == 0 {
		return nil
	}

	query := fmt.Sprintf(`
	INSERT INTO %s (
		upc,
		brand,
		description
	)
	VALUES ($1, $2, $3)
	ON CONFLICT (upc)
	DO UPDATE
	SET description = EXCLUDED.description
	WHERE %s.description IS DISTINCT FROM EXCLUDED.description
`, tableName, tableName)

	var batch pgx.Batch

	for _, row := range productRows {
		batch.Queue(
			query,
			row.UPC,
			row.Brand,
			row.Description,
		)
	}

	results := database.SendBatch(ctx, &batch)
	defer results.Close()

	for range productRows {
		if _, err := results.Exec(); err != nil {
			return err
		}
	}

	return nil
}
