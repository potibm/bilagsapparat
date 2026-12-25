package api

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/closing"
	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/export"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

const (
	xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	zipContentType  = "application/zip"
)

// exportWorkbook sends the event's Excel workbook (docs/excel-export.md).
func (h *Handler) exportWorkbook(c *gin.Context) {
	data, ok := h.exportData(c)
	if !ok {
		return
	}

	options, ok := h.exportOptions(c, data)
	if !ok {
		return
	}

	var buffer bytes.Buffer
	if err := export.Workbook(data, options).Write(&buffer); err != nil {
		h.respondStoreError(c, err)

		return
	}

	attachment(c, export.FileBaseName(data.Event)+".xlsx")
	c.Data(http.StatusOK, xlsxContentType, buffer.Bytes())
}

// exportZIP streams the accountant ZIP: workbook, expenses CSV and all receipts.
func (h *Handler) exportZIP(c *gin.Context) {
	data, ok := h.exportData(c)
	if !ok {
		return
	}

	options, ok := h.exportOptions(c, data)
	if !ok {
		return
	}

	attachment(c, export.FileBaseName(data.Event)+".zip")
	c.Header("Content-Type", zipContentType)
	c.Status(http.StatusOK)

	open := func(document *store.Document) (io.ReadCloser, error) { return h.documents.open(document) }

	if err := export.WriteZIP(c.Writer, data, options, open); err != nil {
		// Headers are sent already; the truncated ZIP fails to open, and the log says why.
		h.logger.Error("writing the export ZIP failed", "event", data.Event.ID, "error", err.Error())
	}
}

func (h *Handler) exportData(c *gin.Context) (*store.ExportData, bool) {
	id, ok := parseID(c)
	if !ok {
		return nil, false
	}

	data, err := h.store.ExportData(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return nil, false
	}

	return data, true
}

// exportOptions adds the closing (income, cash register, checks, surplus) to the export options.
func (h *Handler) exportOptions(c *gin.Context, data *store.ExportData) (export.Options, bool) {
	options := export.OptionsFrom(h.cfg)
	ctx := c.Request.Context()

	input, err := h.closingInput(ctx, data.Event.ID)
	if err != nil {
		h.respondStoreError(c, err)

		return options, false
	}

	previous, err := h.previousEvents(ctx, data.Event)
	if err != nil {
		h.respondStoreError(c, err)

		return options, false
	}

	summary := closing.Summarize(*input, closing.SettingsFrom(h.cfg))
	result := &export.Closing{
		Income:        input.Income,
		Summary:       summary,
		DefaultRateBP: config.PercentToBasisPoints(h.cfg.Tax.DefaultVATRate),
		CashRegister:  h.cfg.Modules.CashRegister,
		Register:      input.Register,
		Denominations: closing.Denominations(h.cfg.Locale.Currency),
		Handovers:     input.Handovers,
		Checks:        closing.Evaluate(h.cfg.Checks, summary),
		Allocations:   data.Event.Allocations,
	}

	if h.cfg.Modules.SurplusAllocation {
		result.Pots = h.cfg.SurplusAllocation.Pots
	}

	for _, event := range previous {
		result.Previous = append(result.Previous, export.PreviousEvent{
			Name: event.Name, Income: event.Income, Expenses: event.Expenses, HasIncome: event.HasIncome,
			Allocations: event.Allocations,
		})
	}

	options.Closing = result

	return options, true
}

func attachment(c *gin.Context, fileName string) {
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	c.Header("X-Content-Type-Options", "nosniff")
}
