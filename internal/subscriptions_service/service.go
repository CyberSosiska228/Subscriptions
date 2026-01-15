package subscriptions

import (
	"context"
	"fmt"
	"net/http"
	repo "online-subscriptions/internal/adapters/postgresql/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type srv struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &srv{
		repo: repo,
		db:   db,
	}
}

func (s *srv) CreateEntry(ctx context.Context, newEntry CreateEntryData) (repo.SubscriptionsEntry, ResponseStatus) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.SubscriptionsEntry{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        fmt.Errorf("invalid start date: %w", err),
		}
	}
	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	params := repo.CreateEntryParams{
		ServiceName: newEntry.ServiceName,
		PriceInRub:  newEntry.PriceInRub,
	}

	userUUID, err := StringToPgUUID(newEntry.UserID)
	if err != nil {
		return repo.SubscriptionsEntry{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        fmt.Errorf("invalid start date: %w", err),
		}
	}
	params.UserID = userUUID

	startDate, err := StringToPgDate(newEntry.SubscriptionStartDate)
	if err != nil {
		return repo.SubscriptionsEntry{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}
	params.SubscriptionStartDate = startDate

	if newEntry.SubscriptionEndDate != "" {
		endDate, err := StringToPgDate(newEntry.SubscriptionEndDate)
		if err != nil {
			return repo.SubscriptionsEntry{}, ResponseStatus{
				StatusCode: http.StatusBadRequest,
				Err:        err,
			}
		}
		params.SubscriptionEndDate = endDate
	}

	createdEntry, err := qtx.CreateEntry(ctx, params)
	if err != nil {
		return repo.SubscriptionsEntry{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	tx.Commit(ctx)
	return createdEntry, ResponseStatus{
		StatusCode: http.StatusCreated,
		Err:        nil,
	}
}

func (s *srv) GetEntryById(ctx context.Context, entryID string) (FullEntryData, ResponseStatus) {
	entryUUID, err := StringToPgUUID(entryID)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	entry, err := s.repo.GetEntryByID(ctx, entryUUID)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusInternalServerError,
			Err:        err,
		}
	}
	return CreateFullEntryData(entry), ResponseStatus{
		StatusCode: http.StatusOK,
		Err:        nil,
	}
}

func (s *srv) ReplaceEntry(ctx context.Context, id string, newEntry CreateEntryData) (FullEntryData, ResponseStatus) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusInternalServerError,
			Err:        err,
		}
	}
	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	newEntryUUID, err := StringToPgUUID(id)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}
	userUUID, err := StringToPgUUID(newEntry.UserID)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}
	subStart, err := StringToPgDate(newEntry.SubscriptionStartDate)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	params := repo.ReplaceEntryParams{
		ID:                    newEntryUUID,
		ServiceName:           newEntry.ServiceName,
		PriceInRub:            newEntry.PriceInRub,
		UserID:                userUUID,
		SubscriptionStartDate: subStart,
	}

	if newEntry.SubscriptionEndDate != "" {
		subEnd, err := StringToPgDate(newEntry.SubscriptionEndDate)
		if err != nil {
			return FullEntryData{}, ResponseStatus{
				StatusCode: http.StatusBadRequest,
				Err:        err,
			}
		}
		params.SubscriptionEndDate = subEnd
	}

	entryToUpdate, err := qtx.ReplaceEntry(ctx, params)
	if err != nil {
		return FullEntryData{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	tx.Commit(ctx)
	return CreateFullEntryData(entryToUpdate), ResponseStatus{
		StatusCode: http.StatusOK,
		Err:        nil,
	}
}

func (s *srv) DeleteEntryByID(ctx context.Context, id string) ResponseStatus {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return ResponseStatus{
			StatusCode: http.StatusInternalServerError,
			Err:        err,
		}
	}
	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	entryId, err := StringToPgUUID(id)
	if err != nil {
		return ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	err = qtx.DeleteEntryByID(ctx, entryId)
	if err != nil {
		return ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}
	tx.Commit(ctx)
	return ResponseStatus{
		StatusCode: http.StatusNoContent,
		Err:        nil,
	}
}

func (s *srv) ListEntries(ctx context.Context, reqParam ListEntriesParams) (ListEntries, ResponseStatus) {
	params := repo.ListEntriesParams{
		Column1: false,
		Column3: false,
		Offset:  0,
		Limit:   50, //default values
	}

	if reqParam.UserID != "" {
		userUUID, err := StringToPgUUID(reqParam.UserID)
		if err != nil {
			return ListEntries{}, ResponseStatus{
				StatusCode: http.StatusBadRequest,
				Err:        err,
			}
		}
		params.UserID = userUUID
		params.Column1 = true
	}

	if reqParam.ServiceName != "" {
		params.ServiceName = reqParam.ServiceName
		params.Column3 = true
	}

	if reqParam.Offset > 0 {
		params.Offset = reqParam.Offset
	}
	if reqParam.Limit > 0 && reqParam.Limit <= 1000 { // some max value
		params.Limit = reqParam.Limit
	}

	entries, err := s.repo.ListEntries(ctx, params)
	if err != nil {
		return ListEntries{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	responseList := make([]FullEntryData, len(entries))
	for i, entry := range entries {
		responseList[i] = CreateFullEntryData(entry)
	}

	return ListEntries{
			NextOffset:    params.Offset + min(params.Limit, int32(len(entries))),
			Subscriptions: responseList,
		}, ResponseStatus{
			StatusCode: http.StatusOK,
			Err:        nil,
		}
}

func (s *srv) Aggregate(ctx context.Context, reqParams AggregateParams) (AggregateResponse, ResponseStatus) {
	params := repo.AggreageteSumParams{
		IncludeParital: reqParams.IncludePartial,
	}
	if len(reqParams.ServicesNames) > 0 {
		params.ServicesNames = reqParams.ServicesNames
	}

	usersIDs := make([]pgtype.UUID, len(reqParams.UsersIDs))
	for i, id := range reqParams.UsersIDs {
		userID, err := StringToPgUUID(id)
		if err != nil {
			return AggregateResponse{}, ResponseStatus{
				StatusCode: http.StatusBadRequest,
				Err:        err,
			}
		}
		usersIDs[i] = userID
	}
	params.UsersIds = usersIDs

	dateFrom, err := StringToPgDate(reqParams.StartDate)
	if err != nil {
		return AggregateResponse{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}
	params.DateFrom = dateFrom

	dateTo, err := StringToPgDate(reqParams.EndDate)
	if err != nil {
		return AggregateResponse{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}
	params.DateTo = dateTo

	fmt.Println(params.DateFrom)
	fmt.Println(params.DateTo)
	fmt.Println(params.IncludeParital)
	fmt.Println(params.ServicesNames)
	fmt.Println(params.UsersIds)

	response, err := s.repo.AggreageteSum(ctx, params)
	if err != nil {
		return AggregateResponse{}, ResponseStatus{
			StatusCode: http.StatusBadRequest,
			Err:        err,
		}
	}

	var total pgtype.Int4
	if err := total.Scan(response); err != nil {
		return AggregateResponse{}, ResponseStatus{
			StatusCode: http.StatusInternalServerError,
			Err:        err,
		}
	}

	return AggregateResponse{
			TotalCost: int(total.Int32),
		}, ResponseStatus{
			StatusCode: http.StatusOK,
			Err:        nil,
		}
}
