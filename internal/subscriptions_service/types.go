package subscriptions

import (
	"context"
	"fmt"
	repo "online-subscriptions/internal/adapters/postgresql/sqlc"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type CreateEntryData struct {
	ServiceName           string `json:"service_name"`
	PriceInRub            int32  `json:"price_in_rub"`
	UserID                string `json:"user_id"`
	SubscriptionStartDate string `json:"start_date"`
	SubscriptionEndDate   string `json:"end_date,omitempty"`
}

type FullEntryData struct {
	ID                    string `json:"id"`
	ServiceName           string `json:"service_name"`
	PriceInRub            int32  `json:"price_in_rub"`
	UserID                string `json:"user_id"`
	SubscriptionStartDate string `json:"start_date"`
	SubscriptionEndDate   string `json:"end_date,omitempty"`
}

func CreateFullEntryData(arg repo.SubscriptionsEntry) FullEntryData {
	return FullEntryData{
		ID:                    arg.ID.String(),
		ServiceName:           arg.ServiceName,
		PriceInRub:            arg.PriceInRub,
		UserID:                arg.UserID.String(),
		SubscriptionStartDate: arg.SubscriptionStartDate.Time.Format("DateOnly"),
		SubscriptionEndDate:   arg.SubscriptionEndDate.Time.Format("DateOnly"),
	}
}

type ListEntriesParams struct {
	UserID      string `json:"user_id"`
	ServiceName string `json:"service_name"`
	PriceInRub  int32  `json:"price_in_rub"`
	Limit       int32  `json:"limit"`
	Offset      int32  `json:"offset"`
}

type CountEntriesParams struct {
	UserID      string `json:"user_id"`
	ServiceName string `json:"service_name"`
	PriceInRub  int32  `json:"price_in_rub"`
}

type ListEntries struct {
	NextOffset    int32           `json:"next_offset"`
	Subscriptions []FullEntryData `json:"subscriptions"`
}

type AggregateParams struct {
	UsersIDs       []string `json:"users_ids"`
	ServicesNames  []string `json:"services_names"`
	StartDate      string   `json:"from"`
	EndDate        string   `json:"to"`
	IncludePartial bool     `json:"include_partial_months"`
}

type AggregateResponse struct {
	TotalCost int `json:"total_cost"`
}

type ResponseStatus struct {
	StatusCode int
	Err        error
}

func StringToPgUUID(str string) (pgtype.UUID, error) {
	var pgUUID pgtype.UUID
	standardUUID, err := uuid.Parse(str)
	if err != nil {
		return pgUUID, err
	}

	bytes := standardUUID[:]
	copy(pgUUID.Bytes[:], bytes)
	pgUUID.Valid = true
	fmt.Println(pgUUID)
	return pgUUID, nil
}

func StringToPgDate(str string) (pgtype.Date, error) {
	var pgDate pgtype.Date
	err := pgDate.Scan(str)
	if err != nil {
		return pgDate, err
	}
	return pgDate, nil
}

type Service interface {
	GetEntryById(ctx context.Context, entryID string) (FullEntryData, ResponseStatus)
	CreateEntry(ctx context.Context, newEntry CreateEntryData) (repo.SubscriptionsEntry, ResponseStatus)
	ReplaceEntry(ctx context.Context, id string, newEntry CreateEntryData) (FullEntryData, ResponseStatus)
	DeleteEntryByID(ctx context.Context, id string) ResponseStatus
	ListEntries(ctx context.Context, reqParams ListEntriesParams) (ListEntries, ResponseStatus)
	Aggregate(ctx context.Context, reqParams AggregateParams) (AggregateResponse, ResponseStatus)
}
