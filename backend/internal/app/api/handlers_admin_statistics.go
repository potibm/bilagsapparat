package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// StatisticsResponse compares all events: results per event and costs per category and budget item.
type StatisticsResponse struct {
	AmountBasis string             `json:"amount_basis"`
	Pots        []string           `json:"pots"`
	Events      []StatisticsEvent  `json:"events"`
	Categories  []StatisticsSeries `json:"categories"`
	BudgetItems []StatisticsSeries `json:"budget_items"`
}

// StatisticsEvent is the result of one event, plus its planned and actual costs over all budget items.
type StatisticsEvent struct {
	PreviousEventView

	Status   string `json:"status"`
	Forecast int64  `json:"forecast"`
	Actual   int64  `json:"actual"`
}

// StatisticsSeries is a category or a master budget item with its forecast and actual per event ID. Events
// that did not plan it are missing from the maps.
type StatisticsSeries struct {
	ID         int64           `json:"id"`
	Key        string          `json:"key,omitempty"`
	Name       string          `json:"name"`
	CategoryID int64           `json:"category_id,omitempty"`
	Forecast   map[int64]int64 `json:"forecast"`
	Actual     map[int64]int64 `json:"actual"`
	Complete   map[int64]bool  `json:"complete,omitempty"`
}

func (h *Handler) getStatistics(c *gin.Context) {
	ctx := c.Request.Context()

	data, err := h.store.StatisticsData(ctx)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	categories, items := statisticsSeries(data.Items)
	response := StatisticsResponse{
		AmountBasis: h.cfg.Tax.AmountBasis,
		Pots:        h.cfg.SurplusAllocation.Pots,
		Events:      make([]StatisticsEvent, 0, len(data.Events)),
		Categories:  categories,
		BudgetItems: items,
	}

	for i := range data.Events {
		event := &data.Events[i]

		result, err := h.eventResult(ctx, event)
		if err != nil {
			h.respondStoreError(c, err)

			return
		}

		view := StatisticsEvent{PreviousEventView: result, Status: event.Status}

		for _, item := range data.Items {
			if item.EventID == event.ID {
				view.Forecast += item.Forecast
				view.Actual += item.Actual
			}
		}

		response.Events = append(response.Events, view)
	}

	c.JSON(http.StatusOK, response)
}

// statisticsSeries groups the planned items per category and per master budget item, in the order of the
// rows (category position, then name).
func statisticsSeries(rows []store.StatisticsItem) (categories, items []StatisticsSeries) {
	categoryIndex := map[int64]int{}
	itemIndex := map[int64]int{}

	for _, row := range rows {
		i, ok := categoryIndex[row.CategoryID]
		if !ok {
			i = len(categories)
			categoryIndex[row.CategoryID] = i
			categories = append(categories, newSeries(row.CategoryID, "", row.CategoryName, 0))
		}

		categories[i].Forecast[row.EventID] += row.Forecast
		categories[i].Actual[row.EventID] += row.Actual

		j, ok := itemIndex[row.MasterBudgetItemID]
		if !ok {
			j = len(items)
			itemIndex[row.MasterBudgetItemID] = j
			items = append(items, newSeries(row.MasterBudgetItemID, row.Key, row.Name, row.CategoryID))
			items[j].Complete = map[int64]bool{}
		}

		items[j].Forecast[row.EventID] += row.Forecast
		items[j].Actual[row.EventID] += row.Actual
		items[j].Complete[row.EventID] = row.IsComplete
	}

	if categories == nil {
		categories = []StatisticsSeries{}
	}

	if items == nil {
		items = []StatisticsSeries{}
	}

	return categories, items
}

func newSeries(id int64, key, name string, categoryID int64) StatisticsSeries {
	return StatisticsSeries{
		ID: id, Key: key, Name: name, CategoryID: categoryID,
		Forecast: map[int64]int64{}, Actual: map[int64]int64{},
	}
}
