package scrappers

import (
	"context"

	"github.com/m-lejwoda/batna-lublin/internal/storage"
)

func ImportFlats(ctx context.Context, investmentStorage storage.InvestmentStorage) {
	ImportInterbudFlats(ctx, investmentStorage)
	ImportMultimelFlats()
}
