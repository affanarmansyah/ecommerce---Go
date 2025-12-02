package handler

import (
	"bytes"
	"net/http"
	"strconv"

	"go-api/internal/application/order"
	"go-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderUseCase  *order.OrderUseCase
	exportService *order.ExportService
}

func NewOrderHandler(orderUseCase *order.OrderUseCase, exportService *order.ExportService) *OrderHandler {
	return &OrderHandler{
		orderUseCase:  orderUseCase,
		exportService: exportService,
	}
}

// CreateOrder godoc
// @Summary Create new order
// @Description Create new order and reduce product stock
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body order.CreateOrderRequest true "Create Order Request"
// @Success 201 {object} response.Response{data=order.OrderResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req order.CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	// Get user ID from context
	userID, _ := c.Get("user_id")

	order, err := h.orderUseCase.CreateOrder(c.Request.Context(), userID.(int), req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Order created successfully", order)
}

// GetOrderByID godoc
// @Summary Get order by ID
// @Description Get order details by ID
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Success 200 {object} response.Response{data=order.OrderResponse}
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/orders/{id} [get]
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid order ID", nil)
		return
	}

	userID, _ := c.Get("user_id")
	roleID, _ := c.Get("role_id")

	order, err := h.orderUseCase.GetOrderByID(c.Request.Context(), orderID, userID.(int), roleID.(int))
	if err != nil {
		if err.Error() == "unauthorized access to order" {
			response.Forbidden(c, err.Error())
		} else {
			response.NotFound(c, err.Error())
		}
		return
	}

	response.Success(c, http.StatusOK, "Order retrieved successfully", order)
}

// GetAllOrders godoc
// @Summary Get all orders
// @Description Get list of orders with filters (Admin: all, Customer: own only)
// @Tags Orders
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param product_code query string false "Product code"
// @Param customer_id query int false "Customer ID (Admin only)"
// @Param keyword query string false "Search keyword"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=order.OrderListResponse}
// @Failure 400 {object} response.Response
// @Router /api/orders [get]
func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	var req order.OrderFilterRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	userID, _ := c.Get("user_id")
	roleID, _ := c.Get("role_id")

	orders, total, page, page_size, err := h.orderUseCase.GetAllOrders(c.Request.Context(), req, userID.(int), roleID.(int))
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Orders retrieved successfully", orders, total, page, page_size)
}

// ExportOrders godoc
// @Summary Export orders
// @Description Export orders to Excel/CSV/PDF format
// @Tags Orders
// @Produce application/octet-stream
// @Security BearerAuth
// @Param format query string true "Export format (excel/csv/pdf)"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param product_code query string false "Product code"
// @Param customer_id query int false "Customer ID (Admin only)"
// @Param keyword query string false "Search keyword"
// @Success 200 {file} binary
// @Failure 400 {object} response.Response
// @Router /api/orders/export [get]
func (h *OrderHandler) ExportOrders(c *gin.Context) {
	format := c.Query("format")
	if format == "" {
		format = "excel"
	}

	// Validate format
	if format != "excel" && format != "csv" && format != "pdf" {
		response.BadRequest(c, "Invalid format. Use: excel, csv, or pdf", nil)
		return
	}

	// Get filters
	var req order.OrderFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	// Get all orders (without pagination for export)
	req.Page = 0
	req.PageSize = 0

	userID, _ := c.Get("user_id")
	roleID, _ := c.Get("role_id")

	orders, _, _, _, err := h.orderUseCase.GetAllOrders(c.Request.Context(), req, userID.(int), roleID.(int))
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	// Export based on format
	var buf *bytes.Buffer
	var contentType string
	var filename string

	switch format {
	case "excel":
		buf, err = h.exportService.ExportToExcel(orders)
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		filename = "orders.xlsx"
	case "csv":
		buf, err = h.exportService.ExportToCSV(orders)
		contentType = "text/csv"
		filename = "orders.csv"
	case "pdf":
		buf, err = h.exportService.ExportToPDF(orders)
		contentType = "application/pdf"
		filename = "orders.pdf"
	}

	if err != nil {
		response.InternalServerError(c, "Failed to export orders", err.Error())
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, contentType, buf.Bytes())
}
