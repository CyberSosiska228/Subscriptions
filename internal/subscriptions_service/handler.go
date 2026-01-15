package subscriptions

import (
	"log"
	"net/http"
	"online-subscriptions/internal/json"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

// CreateEntry godoc
// @Summary Создать новую запись о подписке
// @Description Добавляет запись о новой подписке пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body CreateEntryData true "Данные подписки"
// @Success 201 {object} FullEntryData
// @Failure 400 {object} ResponseStatus
// @Failure 500 {object} ResponseStatus
// @Router /subscriptions [post]
func (h *handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	var newEntry CreateEntryData
	if err := json.Read(r, &newEntry); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response, status := h.service.CreateEntry(r.Context(), newEntry)
	if status.Err != nil {
		log.Println(status.Err)
		http.Error(w, status.Err.Error(), status.StatusCode)
		return
	}
	json.Write(w, status.StatusCode, response)
}

// GetEntryById godoc
// @Summary Получить запись о подписке по ее UUID
// @Description Получает запись о подписке по ее UUID
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID записи"
// @Success 200 {object} FullEntryData
// @Failure 400 {object} ResponseStatus
// @Failure 500 {object} ResponseStatus
// @Router /subscriptions/{id} [get]
func (h *handler) GetEntryById(w http.ResponseWriter, r *http.Request) {
	entryId := chi.URLParam(r, "id")
	response, status := h.service.GetEntryById(r.Context(), entryId)
	if status.Err != nil {
		log.Println(status.Err)
		http.Error(w, status.Err.Error(), status.StatusCode)
		return
	}
	json.Write(w, status.StatusCode, response)
}

// ReplaceEntry godoc
// @Summary Обновить запись по uuid
// @Description Поменять все поля записи с UUID = id на полученные
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID записи"
// @Param input body CreateEntryData true "Новые поля записи"
// @Success 200 {object} FullEntryData
// @Failure 400 {object} ResponseStatus
// @Failure 500 {object} ResponseStatus
// @Router /subscriptions/{id} [put]
func (h *handler) ReplaceEntry(w http.ResponseWriter, r *http.Request) {
	entryId := chi.URLParam(r, "id")
	var updateData CreateEntryData
	if err := json.Read(r, &updateData); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	response, status := h.service.ReplaceEntry(r.Context(), entryId, updateData)
	if status.Err != nil {
		log.Println(status.Err.Error())
		http.Error(w, status.Err.Error(), status.StatusCode)
		return
	}
	json.Write(w, status.StatusCode, response)
}

// DeleteEntryByID godoc
// @Summary Удаляет запись по ее UUID
// @Description Полностью удаляет запись по ее UUID
// @Tags subscriptions
// @Param id path string true "UUID записи"
// @Success 204
// @Failure 400 {object} ResponseStatus
// @Failure 500 {object} ResponseStatus
// @Router /subscriptions/{id} [delete]
func (h *handler) DeleteEntryByID(w http.ResponseWriter, r *http.Request) {
	entryID := chi.URLParam(r, "id")
	status := h.service.DeleteEntryByID(r.Context(), entryID)
	if status.Err != nil {
		log.Println(status.Err)
		http.Error(w, status.Err.Error(), status.StatusCode)
		return
	}
	json.Write(w, status.StatusCode, nil)
}

// ListEntries godoc
// @Summary Возрвращает фильтрованные записи
// @Description Возрвращает записи удвалетваряющие переданным условиям
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "название сервиса"
// @Param price_in_rub query int false "цена подписки"
// @Param limit query int false "ограничение на количество возвращаемых записей"
// @Param offset query int false "сдвиг от первой записи"
// @Success 200 {object} ListEntries
// @Failure 400 {object} ResponseStatus
// @Failure 404 {object} ResponseStatus
// @Failure 500 {object} ResponseStatus
// @Router /subscriptions/ [get]
func (h *handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	priceParam, err := strconv.Atoi(r.URL.Query().Get("price_in_rub"))
	if err != nil {
		priceParam = 0
	}
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil {
		limit = 0
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil {
		offset = 0
	}

	reqParam := ListEntriesParams{
		UserID:      r.URL.Query().Get("user_id"),
		ServiceName: r.URL.Query().Get("service_name"),
		PriceInRub:  int32(priceParam),
		Limit:       int32(limit),
		Offset:      int32(offset),
	}

	response, status := h.service.ListEntries(r.Context(), reqParam)
	if status.Err != nil {
		log.Println(status.Err)
		http.Error(w, status.Err.Error(), status.StatusCode)
		return
	}
	json.Write(w, status.StatusCode, response)
}

// AggreageteSum godoc
// @Summary Возвращает стоимость подписок
// @Description Возрвращает стоимость подписок определенного пользователя/пользователей и сервиса/сервисов за определенный период
// @Tags subscriptions
// @Produce json
// @Param users_ids query []string false "UUID пользователей"
// @Param services_names query []string false "названия сервисов"
// @Param from query string true "дата начала поиска"
// @Param to query string true "дата конца поиска"
// @Param include_partial_months query bool false "включать неполные месяцы в стоимость (default = false)"
// @Success 200 {object} AggregateResponse
// @Failure 400 {object} ResponseStatus
// @Failure 404 {object} ResponseStatus
// @Failure 500 {object} ResponseStatus
// @Router /subscriptions/aggregate [get]
func (h *handler) AggreageteSum(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	incl, err := strconv.ParseBool(r.URL.Query().Get("include_partial_months"))
	if err != nil {
		incl = false
	}

	reqParam := AggregateParams{
		UsersIDs:       queryParams["users_ids"],
		ServicesNames:  queryParams["services_names"],
		StartDate:      queryParams.Get("from"),
		EndDate:        queryParams.Get("to"),
		IncludePartial: incl,
	}

	response, status := h.service.Aggregate(r.Context(), reqParam)
	if status.Err != nil {
		log.Println(status.Err)
		http.Error(w, status.Err.Error(), status.StatusCode)
		return
	}
	json.Write(w, status.StatusCode, response)
}
