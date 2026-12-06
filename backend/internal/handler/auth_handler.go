package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"cyberguard/internal/model"
	"cyberguard/internal/repository"
)

type AuthHandler struct {
	repo *repository.AuthRepository
}

func NewAuthHandler(repo *repository.AuthRepository) *AuthHandler {
	return &AuthHandler{repo: repo}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := &model.User{Username: req.Username, Password: req.Password}
	if err := h.repo.Register(c.Request.Context(), p); err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusCreated, p)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := &model.User{Username: req.Username, Password: req.Password}
	if err := h.repo.Login(c.Request.Context(), p); err != nil {
		internalError(c, err)
		return
	}

	

	fmt.Println("Output: ", req)

	c.JSON(http.StatusFound, "Hallo")
}
