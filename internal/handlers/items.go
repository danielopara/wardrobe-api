package handlers

import (
	"errors"
	"net/http"

	"github.com/danielopara/wardrobe-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type itemInput struct {
	Name      string  `json:"name" binding:"required,max=100"`
	Category  string  `json:"category" binding:"required,oneof=tops trousers footwear accessories underwear"`
	Color     *string `json:"color" binding:"omitempty,max=50"`
	Brand     *string `json:"brand" binding:"omitempty,max=50"`
	Size      *string `json:"size" binding:"omitempty,max=20"`
	IsPrivate bool    `json:"isPrivate"`
}

// GET /items?category=tops
func (h *Handler) ListItems(c *gin.Context) {
	userID := currentUser(c)

	q := h.DB.Where("user_id = ? AND is_private = false", userID)
	if cat := c.Query("category"); cat != "" {
		q = q.Where("category = ?", cat)
	}

	items := []models.Item{}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not load items")
		return
	}
	c.JSON(http.StatusOK, items)
}

// GET /items/:id
func (h *Handler) GetItem(c *gin.Context) {
	item, ok := h.findOwnedItem(c)
	if !ok {
		return
	}
	if item.IsPrivate {
		respondError(c, http.StatusNotFound, "not_found", "Item not found")
		return
	}
	c.JSON(http.StatusOK, item)
}

// POST /items
func (h *Handler) CreateItem(c *gin.Context) {
	var in itemInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}

	item := models.Item{UserId: currentUser(c)}
	applyInput(&item, in)

	if err := h.DB.Create(&item).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not save item")
		return
	}
	c.JSON(http.StatusCreated, item)
}

// PUT /items/:id
func (h *Handler) UpdateItem(c *gin.Context) {
	item, ok := h.findOwnedItem(c)
	if !ok {
		return
	}

	var in itemInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}

	applyInput(&item, in)
	if err := h.DB.Save(&item).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not update item")
		return
	}
	c.JSON(http.StatusOK, item)
}

// DELETE /items/:id
func (h *Handler) DeleteItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	res := h.DB.Where("id = ? AND user_id = ?", id, currentUser(c)).Delete(&models.Item{})
	if res.Error != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not delete item")
		return
	}
	if res.RowsAffected == 0 {
		respondError(c, http.StatusNotFound, "not_found", "Item not found")
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- helpers ----------

func currentUser(c *gin.Context) uuid.UUID {
	return c.MustGet("userID").(uuid.UUID)
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_id", "Invalid item id")
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) findOwnedItem(c *gin.Context) (models.Item, bool) {
	var item models.Item

	id, ok := parseID(c)
	if !ok {
		return item, false
	}

	err := h.DB.First(&item, "id = ? AND user_id = ?", id, currentUser(c)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(c, http.StatusNotFound, "not_found", "Item not found")
		return item, false
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not load item")
		return item, false
	}
	return item, true
}

func applyInput(item *models.Item, in itemInput) {
	item.Name = in.Name
	item.Category = in.Category
	item.Color = in.Color
	item.Brand = in.Brand
	item.Size = in.Size
	item.IsPrivate = in.IsPrivate
}
