package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/malailiyati/socialMedia/internal/models"
	"github.com/malailiyati/socialMedia/internal/repositories"
	"github.com/malailiyati/socialMedia/internal/utils"
	"github.com/malailiyati/socialMedia/pkg"
)

type AuthHandler struct {
	ar *repositories.AuthRepository
}

func NewAuthHandler(ar *repositories.AuthRepository) *AuthHandler {
	return &AuthHandler{ar: ar}
}

// @Summary Login
// @Description Login user dengan email & password
// @Tags auth
// @Accept json
// @Produce json
// @Param body body models.Login true "Login Request"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.Response
// @Router /auth/login [post]
func (a *AuthHandler) Login(ctx *gin.Context) {
	var body models.Login
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Data tidak valid",
		})
		return
	}

	log.Println("Login attempt:", body.Email)

	// cari user by email
	user, err := a.ar.GetUserWithPassword(ctx.Request.Context(), body.Email)
	if err != nil {
		log.Println("User not found / DB error:", err)
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Email atau password salah",
		})
		return
	}

	// bandingkan password
	hc := pkg.NewHashConfig()
	isMatched, err := hc.CompareHashAndPassword(body.Password, user.Password)
	if err != nil {
		log.Println("Password hash error:", err)
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Email atau password salah",
		})
		return
	}

	if !isMatched {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Email atau password salah",
		})
		return
	}

	// generate JWT token
	claims := pkg.NewJWTClaims(user.Id)
	token, err := claims.GenToken()
	if err != nil {
		log.Println("JWT error:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Gagal membuat token",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"token":   token,
	})
}

// Register godoc
// @Summary      Register user baru
// @Description  Membuat akun baru
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      models.Register  true  "Register request"
// @Success      201   {object}  models.Response
// @Failure      400   {object}  models.Response
// @Router       /auth/register [post]
func (a *AuthHandler) Register(ctx *gin.Context) {
	var body models.Register
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Data tidak valid",
		})
		return
	}

	// validasi
	if err := utils.ValidateRegister(models.UserAuth(body)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// hash password
	hc := pkg.NewHashConfig()
	hc.UseRecommended()
	hashedPass, err := hc.GenHash(body.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Gagal membuat password",
		})
		return
	}

	// simpan user
	user, err := a.ar.CreateUser(ctx.Request.Context(), body.Email, hashedPass)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Gagal membuat user",
		})
		return
	}

	// hanya balikin email
	resp := models.RegisterResponse{
		Email: user.Email,
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"user":    resp,
	})
}
