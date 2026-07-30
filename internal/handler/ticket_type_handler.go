package handler

import (
	"net/http"
	"strconv"

	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/response"
	"github.com/dickyybayu/tiketin-api/internal/service"
	"github.com/gin-gonic/gin"
)

type TicketTypeHandler struct {
	ticketTypeService service.TicketTypeService
}

func NewTicketTypeHandler(ticketTypeService service.TicketTypeService) *TicketTypeHandler {
	return &TicketTypeHandler{ticketTypeService: ticketTypeService}
}

func (h *TicketTypeHandler) Create(c *gin.Context) {
	eventID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	var req dto.CreateTicketTypeRequest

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

	result, err := h.ticketTypeService.Create(uint(eventID), req, userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "ticket type created successfully", result)
}

func (h *TicketTypeHandler) FindByEventID(c *gin.Context) {
	eventID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	result, err := h.ticketTypeService.FindByEventID(uint(eventID))
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "ticket types retrieved successfully", result)
}

func (h *TicketTypeHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid ticket type id")
		return
	}

	var req dto.UpdateTicketTypeRequest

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

	result, err := h.ticketTypeService.Update(uint(id), req, userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "ticket type updated successfully", result)
}

func (h *TicketTypeHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid ticket type id")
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

	if err := h.ticketTypeService.Delete(uint(id), userID, userRole); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "ticket type deleted successfully", nil)
}
