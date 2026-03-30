package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/imart/dogs-api-manager/internal/model"
	"github.com/imart/dogs-api-manager/internal/service"
)

// BreedHandler handles HTTP requests for breed operations.
type BreedHandler struct {
	service *service.BreedService
}

// NewBreedHandler creates a new breed handler.
func NewBreedHandler(svc *service.BreedService) *BreedHandler {
	return &BreedHandler{service: svc}
}

// RegisterRoutes sets up all API routes.
func (h *BreedHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.GET("/breeds", h.ListBreeds)
		api.GET("/breeds/search", h.SearchBreeds)
		api.GET("/breeds/random", h.RandomBreed)
		api.GET("/breeds/:name", h.GetBreed)
		api.POST("/breeds", h.CreateBreed)
		api.PUT("/breeds/:name", h.UpdateBreed)
		api.DELETE("/breeds/:name", h.DeleteBreed)
		api.POST("/breeds/:name/sub-breeds", h.AddSubBreed)
		api.DELETE("/breeds/:name/sub-breeds/:sub", h.DeleteSubBreed)
		api.GET("/stats", h.GetStats)
	}
	r.GET("/health", h.HealthCheck)
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func mapError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrBreedNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: errorBody{Code: "BREED_NOT_FOUND", Message: err.Error()}})
	case errors.Is(err, model.ErrBreedExists):
		c.JSON(http.StatusConflict, errorResponse{Error: errorBody{Code: "BREED_EXISTS", Message: err.Error()}})
	case errors.Is(err, model.ErrSubBreedNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: errorBody{Code: "SUB_BREED_NOT_FOUND", Message: err.Error()}})
	case errors.Is(err, model.ErrSubBreedExists):
		c.JSON(http.StatusConflict, errorResponse{Error: errorBody{Code: "SUB_BREED_EXISTS", Message: err.Error()}})
	case errors.Is(err, model.ErrInvalidName):
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{Code: "INVALID_NAME", Message: err.Error()}})
	default:
		c.JSON(http.StatusInternalServerError, errorResponse{Error: errorBody{Code: "INTERNAL_ERROR", Message: "an unexpected error occurred"}})
	}
}

// ListBreeds returns all breeds with optional sort.
func (h *BreedHandler) ListBreeds(c *gin.Context) {
	opts := model.ListOptions{
		Sort: c.DefaultQuery("sort", "asc"),
	}

	breeds, err := h.service.ListBreeds(c.Request.Context(), opts)
	if err != nil {
		mapError(c, err)
		return
	}

	// Build sorted response
	names := service.SortedBreedNames(breeds, opts.Sort)
	type breedItem struct {
		Name      string   `json:"name"`
		SubBreeds []string `json:"subBreeds"`
	}
	result := make([]breedItem, 0, len(names))
	for _, name := range names {
		result = append(result, breedItem{Name: name, SubBreeds: breeds[name]})
	}

	c.JSON(http.StatusOK, gin.H{"breeds": result, "count": len(result)})
}

// SearchBreeds filters breeds by name substring.
func (h *BreedHandler) SearchBreeds(c *gin.Context) {
	query := c.Query("q")
	opts := model.ListOptions{
		Search: query,
		Sort:   c.DefaultQuery("sort", "asc"),
	}

	breeds, err := h.service.ListBreeds(c.Request.Context(), opts)
	if err != nil {
		mapError(c, err)
		return
	}

	names := service.SortedBreedNames(breeds, opts.Sort)
	type breedItem struct {
		Name      string   `json:"name"`
		SubBreeds []string `json:"subBreeds"`
	}
	result := make([]breedItem, 0, len(names))
	for _, name := range names {
		result = append(result, breedItem{Name: name, SubBreeds: breeds[name]})
	}

	c.JSON(http.StatusOK, gin.H{"breeds": result, "count": len(result)})
}

// GetBreed returns a single breed.
func (h *BreedHandler) GetBreed(c *gin.Context) {
	name := c.Param("name")
	entry, err := h.service.GetBreed(c.Request.Context(), name)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, entry)
}

// CreateBreed creates a new breed.
func (h *BreedHandler) CreateBreed(c *gin.Context) {
	var req model.BreedEntry
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{Code: "INVALID_BODY", Message: "invalid request body"}})
		return
	}

	entry, err := h.service.CreateBreed(c.Request.Context(), req)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, entry)
}

// UpdateBreed updates the sub-breeds of an existing breed.
func (h *BreedHandler) UpdateBreed(c *gin.Context) {
	name := c.Param("name")

	var req struct {
		SubBreeds []string `json:"subBreeds"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{Code: "INVALID_BODY", Message: "invalid request body"}})
		return
	}

	entry, err := h.service.UpdateBreed(c.Request.Context(), name, req.SubBreeds)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, entry)
}

// DeleteBreed removes a breed.
func (h *BreedHandler) DeleteBreed(c *gin.Context) {
	name := c.Param("name")
	if err := h.service.DeleteBreed(c.Request.Context(), name); err != nil {
		mapError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// AddSubBreed adds a sub-breed to a breed.
func (h *BreedHandler) AddSubBreed(c *gin.Context) {
	breed := c.Param("name")

	var req struct {
		SubBreed string `json:"subBreed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: errorBody{Code: "INVALID_BODY", Message: "invalid request body"}})
		return
	}

	entry, err := h.service.AddSubBreed(c.Request.Context(), breed, req.SubBreed)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, entry)
}

// DeleteSubBreed removes a sub-breed from a breed.
func (h *BreedHandler) DeleteSubBreed(c *gin.Context) {
	breed := c.Param("name")
	sub := c.Param("sub")

	if err := h.service.DeleteSubBreed(c.Request.Context(), breed, sub); err != nil {
		mapError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RandomBreed returns a random breed.
func (h *BreedHandler) RandomBreed(c *gin.Context) {
	entry, err := h.service.RandomBreed(c.Request.Context())
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, entry)
}

// GetStats returns breed and sub-breed counts.
func (h *BreedHandler) GetStats(c *gin.Context) {
	stats, err := h.service.Stats(c.Request.Context())
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

// HealthCheck returns service status.
func (h *BreedHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
