package handler

import (
	"errors"
	"net/http"
	"strconv"

	apphandler "github.com/ecommerce/user-service/internal/application/handler"
	"github.com/ecommerce/user-service/internal/application/command"
	"github.com/ecommerce/user-service/internal/application/query"
	"github.com/ecommerce/user-service/internal/interfaces/http/dto"
	"github.com/ecommerce/user-service/internal/interfaces/http/middleware"
	"github.com/ecommerce/user-service/pkg/apperrors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type UserHandler struct {
	createUser *apphandler.CreateUserHandler
	login      *apphandler.LoginHandler
	getUser    *apphandler.GetUserHandler
}

func NewUserHandler(
	createUser *apphandler.CreateUserHandler,
	login *apphandler.LoginHandler,
	getUser *apphandler.GetUserHandler,
) *UserHandler {
	return &UserHandler{createUser: createUser, login: login, getUser: getUser}
}

// Register godoc
// @Summary      Register new user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.RegisterRequest true "Registration payload"
// @Success      201  {object} dto.Response
// @Failure      400  {object} dto.ErrorResponse
// @Failure      409  {object} dto.ErrorResponse
// @Router       /auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false, Code: http.StatusBadRequest, Message: err.Error(),
		})
		return
	}

	result, err := h.createUser.Handle(c.Request.Context(), command.CreateUserCommand{
		Email: req.Email, Password: req.Password,
		FirstName: req.FirstName, LastName: req.LastName,
		PhoneNumber: req.PhoneNumber,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.OKMessage("user registered successfully", result))
}

// Login godoc
// @Summary      Login
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "Credentials"
// @Success      200  {object} dto.Response
// @Failure      401  {object} dto.ErrorResponse
// @Router       /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false, Code: http.StatusBadRequest, Message: err.Error(),
		})
		return
	}

	result, err := h.login.Handle(c.Request.Context(), command.LoginCommand{
		Email: req.Email, Password: req.Password,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.OK(result))
}

// GetProfile godoc
// @Summary      Get current user profile
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object} dto.Response
// @Failure      401  {object} dto.ErrorResponse
// @Router       /users/me [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get(middleware.CtxUserID)

	result, err := h.getUser.GetByID(c.Request.Context(), query.GetUserByIDQuery{
		UserID: userID.(string),
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.OK(result))
}

// GetUser godoc
// @Summary      Get user by ID
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id  path string true "User ID"
// @Success      200  {object} dto.Response
// @Failure      404  {object} dto.ErrorResponse
// @Router       /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	result, err := h.getUser.GetByID(c.Request.Context(), query.GetUserByIDQuery{
		UserID: c.Param("id"),
	})
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.OK(result))
}

// ListUsers godoc
// @Summary      List users (admin)
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        page      query int    false "Page"     default(1)
// @Param        per_page  query int    false "Per page" default(20)
// @Param        role      query string false "Role filter"
// @Param        status    query string false "Status filter"
// @Success      200  {object} dto.PaginatedResponse
// @Router       /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	result, err := h.getUser.List(c.Request.Context(), query.ListUsersQuery{
		Page: page, PerPage: perPage,
		Role: c.Query("role"), Status: c.Query("status"),
	})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Success: true,
		Data:    result.Users,
		Meta: dto.MetaData{
			Total: result.Total, Page: result.Page,
			PerPage: result.PerPage, TotalPages: result.TotalPages,
		},
	})
}

func handleError(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, dto.ErrorResponse{
			Success: false, Code: appErr.Code,
			Message: appErr.Message, Detail: appErr.Detail,
		})
		return
	}
	log.Error().Err(err).Msg("unhandled error")
	c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Success: false, Code: http.StatusInternalServerError,
		Message: "internal server error",
	})
}
