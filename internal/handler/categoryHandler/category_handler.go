package categoryhandler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	categoryrequestdto "github.com/ulvinamazow/go-backend-project/internal/DTO/request/categoryRequestDTO"
	"github.com/ulvinamazow/go-backend-project/internal/handler"
	"github.com/ulvinamazow/go-backend-project/internal/middleware"
	"github.com/ulvinamazow/go-backend-project/internal/model"
	categoryservice "github.com/ulvinamazow/go-backend-project/internal/service/categoryService"
)

type CategoryHandler struct {
	categoryService categoryservice.CategoryService
}

func NewCategoryController(categoryService categoryservice.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (categoryHandler *CategoryHandler) CreateCategory(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	var req categoryrequestdto.CategoryRequestDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": handler.ErrInvalidInput.Error()})
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	exists, err := categoryHandler.categoryService.ExistsByName(c.Request.Context(), req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid input",
		})
	}

	if exists {
		c.JSON(http.StatusConflict, gin.H{
			"error": "category already exists",
		})
		return
	}

	category := model.Category{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   userID,
	}

	if err := categoryHandler.categoryService.Create(c.Request.Context(), &category); err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, category)
}

func (categoryHandler *CategoryHandler) DeleteCategory(c *gin.Context) {
	categoryIdStr := c.Param("id")

	categoryID, err := strconv.Atoi(categoryIdStr)
	if err != nil || categoryID < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category ID format"})
		return
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid credentials"})
		return
	}

	category, err := categoryHandler.categoryService.GetByID(c.Request.Context(), int64(categoryID))
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	if category.CreatedBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "you are not authorized to delete this category"})
		return
	}

	if err := categoryHandler.categoryService.Delete(c.Request.Context(), int64(categoryID), int64(userID)); err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "category deleted successfully"})
}

func (categoryHandler *CategoryHandler) UpdateCategory(c *gin.Context) {
	var req categoryrequestdto.CategoryRequestDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": handler.ErrInvalidInput.Error()})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category ID"})
		return
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid credentials"})
		return
	}

	category, err := categoryHandler.categoryService.GetByID(c.Request.Context(), int64(id))
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	if category.CreatedBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "you are not authorized to update this category"})
		return
	}

	category = &model.Category{
		ID:          category.ID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := categoryHandler.categoryService.Update(c.Request.Context(), category); err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "category updated successfully"})
}

func (categoryHandler *CategoryHandler) GetCategoryByID(c *gin.Context) {
	categoryIdStr := c.Param("id")

	categoryID, err := strconv.Atoi(categoryIdStr)
	if err != nil || categoryID < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id parameter",
		})
		return
	}

	category, err := categoryHandler.categoryService.GetByID(c.Request.Context(), int64(categoryID))
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, category)
}

func (categoryHandler *CategoryHandler) ListCategories(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid limit parameter",
		})
		return
	}

	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid offset parameter",
		})
		return
	}

	if limit > 100 {
		limit = 100
	}

	categories, err := categoryHandler.categoryService.List(c.Request.Context(), limit, offset)
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, categories)
}
