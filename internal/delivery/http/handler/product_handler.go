package handler

// Tujuan: Terima HTTP request, validasi input, panggil use case, kirim response
import (
	"net/http"
	"strconv"

	"go-api/internal/application/product"
	"go-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productUseCase *product.ProductUseCase
}

func NewProductHandler(productUseCase *product.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		productUseCase: productUseCase,
	}
}

// CreateProduct godoc
// @Summary Create new product
// @Description Create new product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body product.CreateProductRequest true "Create Product Request"
// @Success 201 {object} response.Response{data=product.ProductResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Router /api/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req product.CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	product, err := h.productUseCase.CreateProduct(c.Request.Context(), req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Product created successfully", product)
}

// GetProductByID godoc
// @Summary Get product by ID
// @Description Get product details by ID
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} response.Response{data=product.ProductResponse}
// @Failure 404 {object} response.Response
// @Router /api/products/{id} [get]
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid product ID", nil)
		return
	}

	product, err := h.productUseCase.GetProductByID(c.Request.Context(), productID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Product retrieved successfully", product)
}

// GetAllProducts godoc
// @Summary Get all products
// @Description Get list of products with filters
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param product_code query string false "Product code (partial match)"
// @Param keyword query string false "Search keyword (name or code)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=product.ProductListResponse}
// @Failure 400 {object} response.Response
// @Router /api/products [get]
func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	var req product.ProductFilterRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	products, total, page, page_size, err := h.productUseCase.GetAllProducts(c.Request.Context(), req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Products retrieved successfully", products, total, page, page_size)
}

// UpdateProduct godoc
// @Summary Update product
// @Description Update product data (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param request body product.UpdateProductRequest true "Update Product Request"
// @Success 200 {object} response.Response{data=product.ProductResponse}
// @Failure 400 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid product ID", nil)
		return
	}

	var req product.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	product, err := h.productUseCase.UpdateProduct(c.Request.Context(), productID, req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Product updated successfully", product)
}

// DeleteProduct godoc
// @Summary Delete product
// @Description Delete product by ID (Admin only)
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid product ID", nil)
		return
	}

	if err := h.productUseCase.DeleteProduct(c.Request.Context(), productID); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.SuccessWithMessage(c, "Product deleted successfully")
}
