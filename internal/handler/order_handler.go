package handler

import (
	"strconv"
	"time"

	"shop-manager/internal/model"
	"shop-manager/internal/service"
	"shop-manager/pkg/errcode"
	"shop-manager/pkg/pagination"
	"shop-manager/pkg/response"

	"github.com/gin-gonic/gin"
)

// OrderHandler handles order creation, status updates, and queries.
type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// CreateOrder godoc
// @Summary Create order
// @Tags orders
// @Accept json
// @Produce json
// @Param request body model.CreateOrderReq true "Order data"
// @Success 201 {object} response.Response{data=model.Order}
// @Router /api/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req model.CreateOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	order, err := h.svc.CreateOrder(c.Request.Context(), req)
	if err != nil {
		handleOrderError(c, err)
		return
	}
	response.Created(c, order)
}

// GetOrder godoc
// @Summary Get order by ID
// @Tags orders
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} response.Response{data=model.Order}
// @Router /api/orders/{id} [get]
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	order, err := h.svc.GetOrder(c.Request.Context(), uint(id))
	if err != nil {
		handleOrderError(c, err)
		return
	}
	response.Success(c, order)
}

// ListOrders godoc
// @Summary List orders
// @Tags orders
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param status query string false "Filter by status"
// @Param start_time query string false "Start time (RFC3339)"
// @Param end_time query string false "End time (RFC3339)"
// @Success 200 {object} response.Response
// @Router /api/orders [get]
func (h *OrderHandler) ListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	page, pageSize = pagination.NormalizePage(page, pageSize)

	status := c.Query("status")
	var startTime, endTime time.Time
	if st := c.Query("start_time"); st != "" {
		startTime, _ = time.Parse(time.RFC3339, st)
	}
	if et := c.Query("end_time"); et != "" {
		endTime, _ = time.Parse(time.RFC3339, et)
	}

	orders, total, err := h.svc.ListOrders(c.Request.Context(), page, pageSize, status, startTime, endTime)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, model.OrderListResp{
		Total:  total,
		Orders: orders,
	})
}

// UpdateOrderStatus godoc
// @Summary Update order status
// @Tags orders
// @Accept json
// @Produce json
// @Param id path int true "Order ID"
// @Param request body model.UpdateOrderStatusReq true "Status update"
// @Success 200 {object} response.Response
// @Router /api/orders/{id}/status [put]
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.UpdateOrderStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.UpdateOrderStatus(c.Request.Context(), uint(id), req.Status); err != nil {
		handleOrderError(c, err)
		return
	}
	response.Success(c, nil)
}

// handleOrderError maps business errors to appropriate HTTP status codes.
func handleOrderError(c *gin.Context, err error) {
	switch err {
	case errcode.ErrProductNotFound, errcode.ErrOrderNotFound:
		response.NotFound(c, err.Error())
	case errcode.ErrProductNotAvailable, errcode.ErrInsufficientStock, errcode.ErrInvalidStatusTransition:
		response.BadRequest(c, err.Error())
	default:
		response.InternalError(c, err.Error())
	}
}
