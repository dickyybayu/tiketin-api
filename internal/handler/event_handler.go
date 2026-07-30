package handler

import (
	"net/http"
	"strconv"

	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"github.com/dickyybayu/tiketin-api/internal/response"
	"github.com/dickyybayu/tiketin-api/internal/service"
	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	eventService service.EventService
}

func NewEventHandler(eventService service.EventService) *EventHandler {
	return &EventHandler{eventService: eventService}
}

func (h *EventHandler) Create(c *gin.Context) {
	var req dto.CreateEventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithDetails(c, http.StatusBadRequest, "invalid request body", response.FormatValidationError(err))
		return
	}

	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return
	}

	userRole, ok := getUserRoleFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user role")
		return
	}

	result, err := h.eventService.Create(req, userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "event created successfully", result)
}

func (h *EventHandler) FindAll(c *gin.Context) {
	var query dto.EventQueryRequest

	if err := c.ShouldBindQuery(&query); err != nil {
		response.ErrorWithDetails(c, http.StatusBadRequest, "invalid query parameter", err.Error())
		return
	}

	result, err := h.eventService.FindAll(query)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.SuccessWithMeta(c, http.StatusOK, "events retrieved successfully", result.Events, result.Meta)
}

func (h *EventHandler) FindAllAdmin(c *gin.Context) {
	var query dto.EventQueryRequest

	if err := c.ShouldBindQuery(&query); err != nil {
		response.ErrorWithDetails(c, http.StatusBadRequest, "invalid query parameter", err.Error())
		return
	}

	result, err := h.eventService.FindAllAdmin(query)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.SuccessWithMeta(c, http.StatusOK, "admin events retrieved successfully", result.Events, result.Meta)
}

func (h *EventHandler) FindByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	result, err := h.eventService.FindByID(uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "event retrieved successfully", result)
}

func (h *EventHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	var req dto.UpdateEventRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithDetails(c, http.StatusBadRequest, "invalid request body", response.FormatValidationError(err))
		return
	}

	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return
	}

	userRole, ok := getUserRoleFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user role")
		return
	}

	result, err := h.eventService.Update(uint(id), req, userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "event updated successfully", result)
}

func (h *EventHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return
	}

	userRole, ok := getUserRoleFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user role")
		return
	}

	if err := h.eventService.Delete(uint(id), userID, userRole); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "event deleted successfully", nil)
}

func (h *EventHandler) Publish(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return
	}

	userRole, ok := getUserRoleFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user role")
		return
	}

	result, err := h.eventService.Publish(uint(id), userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "event published successfully", result)
}

func getUserIDFromContext(c *gin.Context) (uint, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		return 0, false
	}

	return userID, true
}

func getUserRoleFromContext(c *gin.Context) (model.UserRole, bool) {
	userRoleValue, exists := c.Get("user_role")
	if !exists {
		return "", false
	}

	userRole, ok := userRoleValue.(model.UserRole)
	if !ok {
		return "", false
	}

	return userRole, true
}
