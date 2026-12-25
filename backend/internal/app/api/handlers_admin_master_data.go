package api

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

var budgetItemKey = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type CategoryRequest struct {
	Name     string `json:"name"     binding:"required"`
	Position int    `json:"position"`
}

type BudgetItemRequest struct {
	Key        string `json:"key"         binding:"required,max=64"`
	Name       string `json:"name"        binding:"required"`
	CategoryID int64  `json:"category_id" binding:"required,gt=0"`
	Recurring  *bool  `json:"recurring"`
	IsFallback bool   `json:"is_fallback"`
}

func (r *BudgetItemRequest) apply(item *store.MasterBudgetItem) {
	item.Key = r.Key
	item.Name = r.Name
	item.CategoryID = r.CategoryID
	item.IsFallback = r.IsFallback

	if r.Recurring != nil {
		item.Recurring = *r.Recurring
	}
}

func (r *BudgetItemRequest) valid(c *gin.Context) bool {
	if !budgetItemKey.MatchString(r.Key) {
		respondProblem(c, http.StatusBadRequest, "key must be snake_case (a-z, 0-9, _)")

		return false
	}

	return true
}

func (h *Handler) listCategories(c *gin.Context) {
	categories, total, err := h.store.ListCategories(c.Request.Context(), parseListQuery(c))
	h.respondList(c, categories, total, err)
}

func (h *Handler) getCategory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	category, err := h.store.GetCategory(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, category)
}

func (h *Handler) createCategory(c *gin.Context) {
	var request CategoryRequest
	if !bind(c, &request) {
		return
	}

	category := store.MasterCategory{Name: request.Name, Position: request.Position}
	if err := h.store.CreateCategory(c.Request.Context(), &category); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusCreated, category)
}

func (h *Handler) updateCategory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request CategoryRequest
	if !bind(c, &request) {
		return
	}

	category, err := h.store.GetCategory(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	category.Name = request.Name
	category.Position = request.Position

	if err := h.store.UpdateCategory(c.Request.Context(), category); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, category)
}

func (h *Handler) deleteCategory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.store.DeleteCategory(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *Handler) listBudgetItems(c *gin.Context) {
	items, total, err := h.store.ListBudgetItems(c.Request.Context(), parseListQuery(c))
	h.respondList(c, items, total, err)
}

func (h *Handler) getBudgetItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	item, err := h.store.GetBudgetItem(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) createBudgetItem(c *gin.Context) {
	var request BudgetItemRequest
	if !bind(c, &request) || !request.valid(c) {
		return
	}

	item := store.MasterBudgetItem{Recurring: true}
	request.apply(&item)

	if err := h.store.CreateBudgetItem(c.Request.Context(), &item); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) updateBudgetItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request BudgetItemRequest
	if !bind(c, &request) || !request.valid(c) {
		return
	}

	item, err := h.store.GetBudgetItem(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	request.apply(item)

	if err := h.store.UpdateBudgetItem(c.Request.Context(), item); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) deleteBudgetItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.store.DeleteBudgetItem(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}
