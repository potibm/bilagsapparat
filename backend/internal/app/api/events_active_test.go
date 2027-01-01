package api

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActiveEventAPI(t *testing.T) {
	a := newTestAPI(t, admin)

	create := func(year int) int64 {
		w := a.do(http.MethodPost, "/api/admin/events",
			map[string]any{"name": "Party", "year": year, "status": "planning", "is_active": true})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

		return decode[struct{ ID int64 }](t, w).ID
	}
	first, second := create(2027), create(2028)

	active := func() []int64 {
		w := a.do(http.MethodGet, "/api/admin/events?is_active=true&_start=0&_end=10", nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var ids []int64
		for _, event := range decode[[]struct{ ID int64 }](t, w) {
			ids = append(ids, event.ID)
		}

		return ids
	}
	assert.Equal(t, []int64{first}, active())

	lock := map[string]any{"name": "Party", "year": 2027, "status": "locked"}
	w := a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d", first), lock)
	assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())

	w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/events/%d/activate", second), nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, []int64{second}, active())

	w = a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d", first), lock)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/events/%d/activate", first), nil)
	assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())

	w = a.do(http.MethodPost, "/api/admin/events/nope/activate", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}
