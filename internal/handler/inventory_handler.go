package handler

import (
	"strconv"

	"shop-manager/internal/model"
	"shop-manager/internal/service"
	"shop-manager/pkg/errcode"
	"shop-manager/pkg/pagination"
	"shop-manager/pkg/response"

	"github.com/gin-gonic/gin"
)

// InventoryHandler handles stock-in, stock-out, and inventory log HTTP requests.
type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

// StockIn godoc
// @Summary Stock in
// @Tags inventory
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body model.StockOperationReq true "Stock operation"
// @Success 200 {object} response.Response
// @Router /api/products/{id}/stock-in [post]
func (h *InventoryHandler) StockIn(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.StockOperationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.StockIn(c.Request.Context(), uint(id), req.Quantity, req.Note); err != nil {
		if err == errcode.ErrProductNotFound {
			response.NotFound(c, err.Error())
			return
		}
		if err == errcode.ErrInsufficientStock {
			response.BadRequest(c, err.Error())
			return
		}
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// StockOut godoc
// @Summary Stock out
// @Tags inventory
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body model.StockOperationReq true "Stock operation"
// @Success 200 {object} response.Response
// @Router /api/products/{id}/stock-out [post]
func (h *InventoryHandler) StockOut(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.StockOperationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.StockOut(c.Request.Context(), uint(id), req.Quantity, req.Note); err != nil {
		if err == errcode.ErrProductNotFound {
			response.NotFound(c, err.Error())
			return
		}
		if err == errcode.ErrInsufficientStock {
			response.BadRequest(c, err.Error())
			return
		}
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// GetProductLogs godoc
// @Summary Get product inventory logs
// @Tags inventory
// @Produce json
// @Param id path int true "Product ID"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} response.Response
// @Router /api/products/{id}/logs [get]
func (h *InventoryHandler) GetProductLogs(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	page, pageSize = pagination.NormalizePage(page, pageSize)

	logs, total, err := h.svc.GetProductLogs(c.Request.Context(), uint(id), page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, gin.H{
		"total": total,
		"logs":  logs,
	})
}
