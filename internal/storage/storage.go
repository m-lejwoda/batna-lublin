package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/m-lejwoda/batna-lublin/internal/db"
	"github.com/m-lejwoda/batna-lublin/internal/dto"
)

type InvestmentStorage struct {
	db *db.DB
}

func NewInvestmentStorage(db *db.DB) InvestmentStorage {
	return InvestmentStorage{db: db}
}

func (i InvestmentStorage) GetInvestments(ctx context.Context) ([]dto.InvestmentResponse, error) {
	rows, err := i.db.Pool.Query(ctx, "SELECT id, custom_id, name, finish_date, office_location, phone, underground_parking_place, surface_parking_place, garage FROM investment")
	if err != nil {
		fmt.Println("Error Occured")
	}
	defer rows.Close()
	var investments []dto.InvestmentResponse
	for rows.Next() {
		var inv dto.InvestmentResponse
		rows.Scan(&inv.ID, &inv.CustomID, &inv.Name, &inv.FinishDate, &inv.OfficeLocation, &inv.Phone, &inv.UndergroundParkingPlace, &inv.SurfaceParkingPlace, &inv.Garage)
		investments = append(investments, inv)
	}
	return investments, nil
}

func (i InvestmentStorage) GetInvestment(ctx context.Context, id int32) (dto.InvestmentResponse, error) {
	row := i.db.Pool.QueryRow(ctx, "SELECT id, custom_id, name, finish_date, office_location, phone, underground_parking_place, surface_parking_place, garage FROM investment WHERE id=$1", id)
	var inv dto.InvestmentResponse
	row.Scan(&inv.ID, &inv.CustomID, &inv.Name, &inv.FinishDate, &inv.OfficeLocation, &inv.Phone, &inv.UndergroundParkingPlace, &inv.SurfaceParkingPlace, &inv.Garage)
	return inv, nil
}

func (i InvestmentStorage) GetInvestmentByName(ctx context.Context, name string) (dto.InvestmentResponse, error) {
	row := i.db.Pool.QueryRow(ctx, "SELECT id, custom_id, name, finish_date, office_location, phone, underground_parking_place, surface_parking_place, garage FROM investment WHERE name=$1", name)
	var inv dto.InvestmentResponse
	err := row.Scan(&inv.ID, &inv.CustomID, &inv.Name, &inv.FinishDate, &inv.OfficeLocation, &inv.Phone, &inv.UndergroundParkingPlace, &inv.SurfaceParkingPlace, &inv.Garage)
	return inv, err
}

func (i InvestmentStorage) CreateInvestment(ctx context.Context, investment dto.CreateInvestmentRequest) (dto.InvestmentResponse, error) {
	row := i.db.Pool.QueryRow(ctx, `INSERT INTO investment (custom_id, name, finish_date, office_location, phone, underground_parking_place, surface_parking_place, garage)
	Values($1, $2, $3, $4, $5, $6, $7, $8)
	Returning id, custom_id, name, finish_date, office_location, phone, underground_parking_place, surface_parking_place, garage
	`, investment.CustomID, investment.Name, investment.FinishDate, investment.OfficeLocation, investment.Phone, investment.UndergroundParkingPlace, investment.SurfaceParkingPlace, investment.Garage)
	var inv dto.InvestmentResponse
	err := row.Scan(&inv.ID, &inv.CustomID, &inv.Name, &inv.FinishDate, &inv.OfficeLocation, &inv.Phone, &inv.UndergroundParkingPlace, &inv.SurfaceParkingPlace, &inv.Garage)
	if err != nil {
		return dto.InvestmentResponse{}, fmt.Errorf("insert investment: %w", err)
	}
	return inv, nil
}

func (i InvestmentStorage) GetFlats(ctx context.Context, id int32) ([]dto.FlatResponse, error) {
	rows, err := i.db.Pool.Query(ctx, "SELECT id, custom_id, name, floor_area, layout, floor, flat_number, building_number, rooms_number, balcony, investment_id From flat WHERE investment_id=$1", id)
	if err != nil {
		fmt.Println(err)
	}
	var flats []dto.FlatResponse
	defer rows.Close()
	for rows.Next() {
		var flat dto.FlatResponse
		rows.Scan(&flat.ID, &flat.CustomID, &flat.Name, &flat.FloorArea, &flat.Layout, &flat.Floor, &flat.FlatNumber, &flat.BuildingNumber, &flat.RoomsNumber, &flat.Balcony, &flat.InvestmentID)
		flats = append(flats, flat)
	}
	return flats, nil
}
func (i InvestmentStorage) GetFlatsFromInvestment(ctx context.Context, investment string) ([]dto.FlatResponse, error) {
	query := `
	SELECT 
		f.id, f.custom_id, f.name, f.floor_area, f.layout, 
		f.floor, f.flat_number, f.building_number, f.rooms_number, 
		f.balcony, f.investment_id
	FROM flat f
	JOIN investment inv ON f.investment_id = inv.id
	WHERE inv.name = $1
`
	rows, err := i.db.Pool.Query(ctx, query, investment)
	if err != nil {
		fmt.Println(err)
	}
	var flats []dto.FlatResponse
	defer rows.Close()
	for rows.Next() {
		var flat dto.FlatResponse
		rows.Scan(&flat.ID, &flat.CustomID, &flat.Name, &flat.FloorArea, &flat.Layout, &flat.Floor, &flat.FlatNumber, &flat.BuildingNumber, &flat.RoomsNumber, &flat.Balcony, &flat.InvestmentID)
		flats = append(flats, flat)
	}
	return flats, nil
}

func (i InvestmentStorage) GetFlat(ctx context.Context, flatID int32) (dto.FlatResponse, error) {
	row := i.db.Pool.QueryRow(ctx, "SELECT id, custom_id, name, floor_area, layout, floor, flat_number, building_number, rooms_number, balcony, investment_id from flat WHERE id=$1", flatID)
	var flat dto.FlatResponse
	row.Scan(&flat.ID, &flat.CustomID, &flat.Name, &flat.FloorArea, &flat.Layout, &flat.Floor, &flat.BuildingNumber, &flat.RoomsNumber, &flat.Balcony, &flat.InvestmentID)
	return flat, nil
}

func (i InvestmentStorage) CreateFlat(ctx context.Context, createFlat dto.CreateFlatRequest) (dto.FlatResponse, error) {
	row := i.db.Pool.QueryRow(ctx, `INSERT INTO (custom_id, name, floor_area, layout, floor, flat_number, building_number, rooms_number, balcony, investment_id)
	Values($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	Returning id, custom_id, name, floor_area, layout, floor, flat_number, building_number, rooms_number, balcony, investment_id`,
		createFlat.CustomID, createFlat.Name, createFlat.FloorArea, createFlat.Layout, createFlat.Floor, createFlat.FlatNumber, createFlat.BuildingNumber, createFlat.RoomsNumber, createFlat.RoomsNumber, createFlat.Balcony, createFlat.InvestmentID)
	var flat dto.FlatResponse
	row.Scan(&flat.ID, &flat.CustomID, &flat.Name, &flat.FloorArea, &flat.Layout, &flat.Floor, &flat.FlatNumber, &flat.BuildingNumber, &flat.RoomsNumber, &flat.Balcony, &flat.InvestmentID)
	return flat, nil
}

func (i InvestmentStorage) GetAllFlatStatuses(ctx context.Context, investment string) ([]dto.FlatResponse, error) {
	query := `
		SELECT
			f.id, f.custom_id, f.name, f.floor_area, f.layout,
			f.floor, f.flat_number, f.building_number, f.rooms_number,
			f.balcony, f.investment_id,
			fs.id, fs.price, fs.currency, fs.status, fs.created_at
		FROM flat f
		JOIN investment i ON i.id = f.investment_id
		LEFT JOIN flat_status fs ON fs.flat_id = f.id
		WHERE i.name = $1
		ORDER BY f.id ASC, fs.created_at DESC, fs.id DESC
	`

	rows, err := i.db.Pool.Query(ctx, query, investment)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var order []int32
	byID := make(map[int32]*dto.FlatResponse)

	for rows.Next() {
		var (
			flatID          int32
			customID        string
			name            string
			floorArea       int32
			layout          string
			floor           int32
			flatNumber      string
			buildingNumber  string
			roomsNumber     int32
			balcony         bool
			invID           int32
			statusID        *int32
			price           *int32
			currency        *string
			status          *string
			statusCreatedAt *time.Time
		)

		if err := rows.Scan(
			&flatID, &customID, &name, &floorArea, &layout,
			&floor, &flatNumber, &buildingNumber, &roomsNumber,
			&balcony, &invID,
			&statusID, &price, &currency, &status, &statusCreatedAt,
		); err != nil {
			return nil, err
		}

		flatItem, exists := byID[flatID]
		if !exists {
			flatItem = &dto.FlatResponse{
				ID:             flatID,
				CustomID:       customID,
				Name:           name,
				FloorArea:      floorArea,
				Layout:         layout,
				Floor:          floor,
				FlatNumber:     flatNumber,
				BuildingNumber: buildingNumber,
				RoomsNumber:    roomsNumber,
				Balcony:        balcony,
				InvestmentID:   invID,
				Statuses:       []dto.FlatStatusResponse{},
			}
			byID[flatID] = flatItem
			order = append(order, flatID)
		}

		if statusID != nil {
			st := dto.FlatStatusResponse{
				FlatID: *statusID,
			}
			if price != nil {
				st.Price = *price
			}
			if currency != nil {
				st.Currency = *currency
			}
			if status != nil {
				st.Status = *status
			}
			if statusCreatedAt != nil {
				st.CreatedAt = *statusCreatedAt
			}
			flatItem.Statuses = append(flatItem.Statuses, st)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]dto.FlatResponse, 0, len(order))
	for _, id := range order {
		result = append(result, *byID[id])
	}

	return result, nil
}
