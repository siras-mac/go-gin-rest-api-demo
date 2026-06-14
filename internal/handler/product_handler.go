package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/domain"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/pkg/response"
	"github.com/sirasirapavarad/go-gin-rest-api-demo/internal/usecase"
)

type ProductHandler struct {
	uc *usecase.ProductUsecase
}

func NewProductHandler(uc *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

type productRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	product := &domain.Product{Name: req.Name, Description: req.Description, Price: req.Price, Stock: req.Stock}
	if err := h.uc.Create(c.Request.Context(), product); err != nil {
		response.Error(c, http.StatusInternalServerError, "could not create product")
		return
	}
	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	product, err := h.uc.GetByID(c.Request.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not fetch product")
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	items, err := h.uc.List(c.Request.Context(), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not list products")
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "limit": limit, "offset": offset})
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	product := &domain.Product{ID: id, Name: req.Name, Description: req.Description, Price: req.Price, Stock: req.Stock}
	err = h.uc.Update(c.Request.Context(), product)
	if errors.Is(err, domain.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not update product")
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	err = h.uc.Delete(c.Request.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not delete product")
		return
	}
	c.Status(http.StatusNoContent)
}
