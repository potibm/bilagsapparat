// Package api holds the business endpoints. They are attached to the hub's /api/admin and /api/me groups.
package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/config"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// Handler serves the business endpoints.
type Handler struct {
	store     *store.Store
	cfg       *config.Config
	logger    *slog.Logger
	users     *userSync
	documents documentStorage
}

// New creates the handler. Uploaded documents are stored below uploadDir.
func New(db *store.Store, cfg *config.Config, logger *slog.Logger, uploadDir string) *Handler {
	return &Handler{
		store:     db,
		cfg:       cfg,
		logger:    logger,
		users:     newUserSync(db, logger),
		documents: documentStorage{dir: uploadDir},
	}
}

// RegisterAdminRoutes attaches the admin endpoints (hub.Config.RegisterAdminRoutes).
func (h *Handler) RegisterAdminRoutes(g *gin.RouterGroup) {
	g.Use(h.users.middleware())

	g.GET("/events", h.listEvents)
	g.POST("/events", h.createEvent)
	g.GET("/events/:id", h.getEvent)
	g.PUT("/events/:id", h.updateEvent)
	g.DELETE("/events/:id", h.deleteEvent)
	g.GET("/events/:id/rollover", h.getRollover)
	g.POST("/events/:id/activate", h.activateEvent)
	g.GET("/events/:id/export.xlsx", h.exportWorkbook)
	g.GET("/events/:id/export.zip", h.exportZIP)
	g.GET("/events/:id/closing", h.getClosing)
	g.PUT("/events/:id/closing/decision", h.decideClosing)
	g.PUT("/events/:id/closing/control-figures", h.saveControlFigures)
	g.PUT("/events/:id/cash-register", h.saveCashRegister)
	g.POST("/events/:id/import/presale", h.importPresale)
	g.POST("/income-sources", h.createIncomeSource)
	g.PUT("/income-sources/:id", h.updateIncomeSource)
	g.DELETE("/income-sources/:id", h.deleteIncomeSource)
	g.POST("/cash-handovers", h.createCashHandover)
	g.PUT("/cash-handovers/:id", h.updateCashHandover)
	g.DELETE("/cash-handovers/:id", h.deleteCashHandover)
	g.POST("/events/:id/rollover", h.applyRollover)
	g.GET("/statistics", h.getStatistics)

	g.GET("/categories", h.listCategories)
	g.POST("/categories", h.createCategory)
	g.GET("/categories/:id", h.getCategory)
	g.PUT("/categories/:id", h.updateCategory)
	g.DELETE("/categories/:id", h.deleteCategory)

	g.GET("/budget-items", h.listBudgetItems)
	g.POST("/budget-items", h.createBudgetItem)
	g.GET("/budget-items/:id", h.getBudgetItem)
	g.PUT("/budget-items/:id", h.updateBudgetItem)
	g.DELETE("/budget-items/:id", h.deleteBudgetItem)

	g.GET("/event-budget-items", h.listEventBudgetItems)
	g.POST("/event-budget-items", h.createEventBudgetItem)
	g.GET("/event-budget-items/:id", h.getEventBudgetItem)
	g.PUT("/event-budget-items/:id", h.updateEventBudgetItem)
	g.DELETE("/event-budget-items/:id", h.deleteEventBudgetItem)

	g.GET("/expenses", h.listExpenses)
	g.POST("/expenses", h.createExpense)
	g.GET("/expenses/:id", h.getExpense)
	g.PUT("/expenses/:id", h.updateExpense)
	g.DELETE("/expenses/:id", h.deleteExpense)
	g.POST("/expenses/:id/review", h.reviewExpense)
	g.POST("/expenses/:id/reopen", h.reopenExpense)
	g.POST("/expenses/:id/pay", h.payExpense)
	g.POST("/expenses/:id/unpay", h.unpayExpense)
	g.POST("/expenses/:id/apply-einvoice", h.applyEInvoice)
	g.POST("/expenses/:id/documents", h.uploadExpenseDocument)
	g.GET("/documents/:id/file", h.getDocumentFile)
	g.POST("/documents/:id/void", h.voidDocument)

	g.GET("/vendors", h.listVendors)
	g.POST("/vendors", h.createVendor)
	g.GET("/vendors/:id", h.getVendor)
	g.PUT("/vendors/:id", h.updateVendor)
	g.DELETE("/vendors/:id", h.deleteVendor)
	g.GET("/vendors/:id/suggestion", h.getVendorSuggestion)

	g.GET("/users", h.listUsers)
	g.GET("/users/:id", h.getUser)
}

// RegisterUserRoutes attaches the endpoints every authenticated user may use (hub.Config.RegisterUserRoutes).
func (h *Handler) RegisterUserRoutes(g *gin.RouterGroup) {
	g.Use(h.users.middleware())

	g.GET("/profile", h.getProfile)
	g.PUT("/profile", h.updateProfile)

	g.GET("/capture", h.getCaptureContext)
	g.POST("/expenses", h.captureExpense)
	g.POST("/einvoice", h.inspectEInvoice)
	g.GET("/expenses", h.listMyExpenses)
	g.GET("/expenses/:id", h.getMyExpense)
	g.GET("/documents/:id/file", h.getMyDocumentFile)
}

// reservedListParams are the React Admin list parameters; every other query parameter is a filter.
var reservedListParams = map[string]bool{"_start": true, "_end": true, "_sort": true, "_order": true, "id": true}

func parseListQuery(c *gin.Context) store.ListQuery {
	start, _ := strconv.Atoi(c.Query("_start"))
	end, _ := strconv.Atoi(c.Query("_end"))

	q := store.ListQuery{
		Start:   start,
		End:     end,
		Sort:    c.Query("_sort"),
		Order:   c.Query("_order"),
		Filters: map[string]string{},
	}

	for _, raw := range c.QueryArray("id") {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
			q.IDs = append(q.IDs, id)
		}
	}

	for name, values := range c.Request.URL.Query() {
		if !reservedListParams[name] && len(values) > 0 {
			q.Filters[name] = values[0]
		}
	}

	return q
}

func (h *Handler) respondList(c *gin.Context, records any, total int64, err error) {
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.JSON(http.StatusOK, records)
}

// parseID reads the :id path parameter; on failure it answers 400 and returns false.
func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		respondProblem(c, http.StatusBadRequest, "Invalid ID format")

		return 0, false
	}

	return id, true
}

// bind parses the JSON body; on failure it answers 400 and returns false.
func bind(c *gin.Context, request any) bool {
	if err := c.ShouldBindJSON(request); err != nil {
		respondProblem(c, http.StatusBadRequest, "Invalid request: "+err.Error())

		return false
	}

	return true
}

// respondStoreError maps the store's sentinel errors to HTTP problems.
func (h *Handler) respondStoreError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		respondProblem(c, http.StatusNotFound, "Not found")
	case errors.Is(err, store.ErrDuplicate):
		respondProblem(c, http.StatusConflict, "An entry with this name or key already exists")
	case errors.Is(err, store.ErrActiveEvent), errors.Is(err, store.ErrActivateLocked):
		respondProblem(c, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrInUse):
		respondProblem(c, http.StatusConflict, "Still in use, cannot be deleted")
	case errors.Is(err, store.ErrInvalidReference):
		respondProblem(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrDuplicateInvoice):
		respondProblem(c, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrInvalidExpense):
		respondProblem(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrInvalidSortField):
		respondProblem(c, http.StatusBadRequest, err.Error())
	default:
		h.logger.Error("Request failed", "error", err, "path", c.FullPath())
		respondProblem(c, http.StatusInternalServerError, "Internal error")
	}
}

// ProblemDetails is an RFC 7807 error response.
type ProblemDetails struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

func respondProblem(c *gin.Context, status int, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, ProblemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(status),
		Status:   status,
		Detail:   detail,
		Instance: c.Request.RequestURI,
	})
}
