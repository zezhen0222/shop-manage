package handler

import (
	"strconv"
	"time"

	"shop-manager/internal/service"
	"shop-manager/pkg/errcode"
	"shop-manager/pkg/response"

	"github.com/gin-gonic/gin"
)

// StatsHandler handles business analytics HTTP requests (revenue, top products, inventory alerts).
type StatsHandler struct {
	svc *service.StatsService
}

func NewStatsHandler(svc *service.StatsService) *StatsHandler {
	return &StatsHandler{svc: svc}
}

// GetRevenue godoc
// @Summary Get revenue statistics
// @Tags stats
// @Produce json
// @Param start query string false "Start time (RFC3339)"
// @Param end query string false "End time (RFC3339)"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "invalid time range (start after end)"
// @Router /api/stats/revenue [get]
func (h *StatsHandler) GetRevenue(c *gin.Context) {
	var start, end time.Time
	if st := c.Query("start"); st != "" {
		start, _ = time.Parse(time.RFC3339, st)
	}
	if et := c.Query("end"); et != "" {
		end, _ = time.Parse(time.RFC3339, et)
	}
	revenue, err := h.svc.GetRevenue(c.Request.Context(), start, end)
	if err != nil {
		if err == errcode.ErrInvalidTimeRange {
			response.BadRequest(c, err.Error())
			return
		}
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, gin.H{
		"revenue": revenue,
	})
}

// GetTopProducts godoc
// @Summary Get top products by sales
// @Tags stats
// @Produce json
// @Param limit query int false "Limit"
// @Success 200 {object} response.Response
// @Router /api/stats/top-products [get]
func (h *StatsHandler) GetTopProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	products, err := h.svc.GetTopProducts(c.Request.Context(), limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, products)
}

// GetLowStockProducts godoc
// @Summary Get low stock products
// @Tags stats
// @Produce json
// @Param threshold query int false "Threshold"
// @Success 200 {object} response.Response
// @Router /api/stats/inventory-alert [get]
func (h *StatsHandler) GetLowStockProducts(c *gin.Context) {
	threshold, _ := strconv.Atoi(c.DefaultQuery("threshold", "10"))
	products, err := h.svc.GetLowStockProducts(c.Request.Context(), threshold)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, products)
}
