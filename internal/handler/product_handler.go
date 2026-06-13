// Package handler implements HTTP handlers for all API endpoints.
// Each handler extracts request parameters, calls the corresponding service method,
// and returns a uniform JSON response via the response package.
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

// ProductHandler handles product-related HTTP requests.
type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// CreateProduct godoc
// @Summary Create product
// @Tags products
// @Accept json
// @Produce json
// @Param request body model.CreateProductReq true "Product data"
// @Success 201 {object} response.Response{data=model.Product}
// @Router /api/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req model.CreateProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	product, err := h.svc.CreateProduct(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Created(c, product)
}

// GetProduct godoc
// @Summary Get product by ID
// @Tags products
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.Response{data=model.Product}
// @Router /api/products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	product, err := h.svc.GetProduct(c.Request.Context(), uint(id))
	if err != nil {
		if err == errcode.ErrProductNotFound {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, product)
}

// UpdateProduct godoc
// @Summary Update product
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body model.UpdateProductReq true "Product update data"
// @Success 200 {object} response.Response{data=model.Product}
// @Router /api/products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.UpdateProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	product, err := h.svc.UpdateProduct(c.Request.Context(), uint(id), req)
	if err != nil {
		if err == errcode.ErrProductNotFound {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, product)
}

// UpdateProductStatus godoc
// @Summary Update product status (active/inactive)
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body model.UpdateProductReq true "Status data"
// @Success 200 {object} response.Response{data=model.Product}
// @Router /api/products/{id}/status [put]
func (h *ProductHandler) UpdateProductStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.UpdateProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	product, err := h.svc.UpdateProduct(c.Request.Context(), uint(id), req)
	if err != nil {
		if err == errcode.ErrProductNotFound {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, product)
}

// ListProducts godoc
// @Summary List products
// @Tags products
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param status query string false "Filter by status"
// @Success 200 {object} response.Response{data=model.ProductListResp}
// @Router /api/products [get]
func (h *ProductHandler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	page, pageSize = pagination.NormalizePage(page, pageSize)

	var status *string
	if s := c.Query("status"); s != "" {
		status = &s
	}

	products, total, err := h.svc.ListProducts(c.Request.Context(), page, pageSize, status)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, model.ProductListResp{
		Total:    total,
		Products: products,
	})
}

// notFoundOrInternal maps ErrProductNotFound/ErrOrderNotFound to 404, everything else to 500.
func notFoundOrInternal(c *gin.Context, err error) {
	if err == errcode.ErrProductNotFound || err == errcode.ErrOrderNotFound {
		response.NotFound(c, err.Error())
		return
	}
	response.InternalError(c, err.Error())
}
