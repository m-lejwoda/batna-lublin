package scrappers

import (
	"context"
	"fmt"

	"github.com/m-lejwoda/batna-lublin/internal/dto"
	"github.com/m-lejwoda/batna-lublin/internal/storage"
)

func ImportFlats(ctx context.Context, investmentStorage storage.InvestmentStorage) {
	ImportInterbudFlats(ctx, investmentStorage)
	ImportMultimelFlats(ctx, investmentStorage)
}

func CheckIfFlatExists(customID string, flats []dto.FlatResponse) (dto.FlatResponse, bool) {
	flatsLength := len(flats)
	for i := range flatsLength {
		if customID == flats[i].CustomID {
			return flats[i], true
		}
	}
	return dto.FlatResponse{}, false
}

func CheckIfStatusIsDifferent(price int32, status string, flat dto.FlatResponse) (dto.FlatResponse, bool) {
	fmt.Println("CheckIfStatusIsDifferent")
	if flat.Statuses[0].Price != price || flat.Statuses[0].Status != status {
		return flat, true
	}
	return flat, false
}
