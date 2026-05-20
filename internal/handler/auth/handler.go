package authhandler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	authdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/auth"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

type Handler struct {
	svc authdomain.Service
}

func New(svc authdomain.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Login(c *gin.Context) {
	var req authdomain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apierror.ValidationError(bindingErrors(err)))
		return
	}
	res, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		response.Error(c, toAppError(err))
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *Handler) Signup(c *gin.Context) {
	var req authdomain.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apierror.ValidationError(bindingErrors(err)))
		return
	}
	res, err := h.svc.Signup(c.Request.Context(), req)
	if err != nil {
		response.Error(c, toAppError(err))
		return
	}
	response.Success(c, http.StatusCreated, res)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req authdomain.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apierror.ValidationError(bindingErrors(err)))
		return
	}
	res, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Error(c, toAppError(err))
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *Handler) Logout(c *gin.Context) {
	var req authdomain.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apierror.ValidationError(bindingErrors(err)))
		return
	}
	if err := h.svc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		response.Error(c, toAppError(err))
		return
	}
	c.Status(http.StatusNoContent)
}

func toAppError(err error) *apierror.AppError {
	var appErr *apierror.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return apierror.ServerError()
}

func bindingErrors(err error) map[string]string {
	details := make(map[string]string)
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			details[strings.ToLower(fe.Field())] = validationMsg(fe.Tag())
		}
		return details
	}
	details["request"] = err.Error()
	return details
}

func validationMsg(tag string) string {
	switch tag {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too short"
	case "max":
		return "Value is too long"
	case "oneof":
		return "Invalid value"
	default:
		return "Invalid value"
	}
}
