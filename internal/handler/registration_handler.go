package handler

import (
	"net/http"
	"strconv"

	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/response"
	"github.com/dickyybayu/tiketin-api/internal/service"
	"github.com/gin-gonic/gin"
)

type RegistrationHandler struct {
	registrationService service.RegistrationService
}

func NewRegistrationHandler(registrationService service.RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{registrationService: registrationService}
}

func (h *RegistrationHandler) Register(c *gin.Context) {
	eventID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid event id")
		return
	}

	var req dto.CreateRegistrationRequest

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

	result, err := h.registrationService.Register(uint(eventID), req, userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "registration created successfully", result)
}

func (h *RegistrationHandler) FindMyRegistrations(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "invalid user context")
		return
	}

	result, err := h.registrationService.FindMyRegistrations(userID)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "my registrations retrieved successfully", result)
}

func (h *RegistrationHandler) FindByEventID(c *gin.Context) {
	eventID, err := strconv.Atoi(c.Param("id"))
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

	result, err := h.registrationService.FindByEventID(uint(eventID), userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "event registrations retrieved successfully", result)
}

func (h *RegistrationHandler) Cancel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid registration id")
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

	result, err := h.registrationService.Cancel(uint(id), userID, userRole)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "registration cancelled successfully", result)
}
