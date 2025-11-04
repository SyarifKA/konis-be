package usecase

import (
	"errors"
	"time"

	"github.com/SyarifKA/konis-be/internal/application/dto"
	"github.com/SyarifKA/konis-be/internal/domain/entity"
	"github.com/SyarifKA/konis-be/pkg/config"
	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthUseCase struct {
	db     *gorm.DB
	config *config.Config
}

func NewAuthUseCase(db *gorm.DB, conf *config.Config) *AuthUseCase {
	return &AuthUseCase{
		db:     db,
		config: conf,
	}
}

func (uc *AuthUseCase) Register(form dto.CreateUserReq) (dto.UserRes, error) {
	var existing entity.User
	if err := uc.db.Where("email = ?", form.Email).First(&existing).Error; err == nil {
		return dto.UserRes{}, errors.New("email already registered")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.UserRes{}, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(form.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserRes{}, err
	}

	user := entity.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: string(hashed),
	}

	if err := uc.db.Create(&user).Error; err != nil {
		return dto.UserRes{}, err
	}

	res := dto.UserRes{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	return res, nil
}

func (uc *AuthUseCase) Login(form dto.LoginUserReq) (dto.LoginRes, *dto.ApiStatus) {
	var user entity.User
	if err := uc.db.Where("email = ?", form.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// return dto.LoginRes{}, errors.New("invalid email or password")
			return dto.LoginRes{}, dto.StatusNotFound.WithMessage("email not registered")
		}
		return dto.LoginRes{}, dto.StatusBadRequest
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(form.Password)); err != nil {
		return dto.LoginRes{}, dto.StatusBadRequest.WithMessage("invalid password")
	}

	// Buat token JWT
	secret := uc.config.JwtSecret
	if secret == "" {
		secret = "default_secret" // fallback agar tidak panic
	}

	claims := jwt.MapClaims{
		"sub":  user.ID,
		"name": user.Name,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return dto.LoginRes{}, dto.StatusSystemError
	}

	// Return response DTO
	res := dto.LoginRes{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Token: signed,
	}

	return res, nil
}
