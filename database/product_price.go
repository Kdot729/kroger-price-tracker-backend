package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	krogerPriceTrackerModel "kroger-price-tracker-backend/model"

	coreModuleType "github.com/Kdot729/go-core-module/types"
)

func InsertProductPrices(
	ctx context.Context,
	database *pgxpool.Pool,
	tableName string,
	productPriceRows krogerPriceTrackerModel.ProductPriceRows,
) error {

	if len(productPriceRows) == 0 {
		return nil
	}

	_, err := database.CopyFrom(
		ctx,
		pgx.Identifier{tableName},
		coreModuleType.StringSlice{"upc", "regular_price", "promo_price"},
		pgx.CopyFromSlice(len(productPriceRows), func(index int) ([]any, error) {
			row := productPriceRows[index]
			return coreModuleType.AnySlice{
				row.UPC,
				row.RegularPrice,
				row.PromoPrice,
			}, nil
		}),
	)

	return err
}
