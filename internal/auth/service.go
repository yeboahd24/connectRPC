package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"connectrpc.com/connect"
	authv1 "connectrpc-auth/gen/proto/auth/v1"
	"connectrpc-auth/internal/db"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte("your-secret-key-change-in-production")

type AuthService struct {
	db *db.DB
}

func NewAuthService(database *db.DB) *AuthService {
	return &AuthService{db: database}
}

func (s *AuthService) Signup(ctx context.Context, req *connect.Request[authv1.SignupRequest]) (*connect.Response[authv1.SignupResponse], error) {
	exists, err := s.db.UserExists(req.Msg.Email)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if exists {
		return nil, connect.NewError(connect.CodeAlreadyExists, errors.New("user already exists"))
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Msg.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	userID := generateID()
	if err := s.db.CreateUser(userID, req.Msg.Email, string(hashedPassword)); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&authv1.SignupResponse{
		UserId:  userID,
		Message: "User created successfully",
	}), nil
}

func (s *AuthService) Login(ctx context.Context, req *connect.Request[authv1.LoginRequest]) (*connect.Response[authv1.LoginResponse], error) {
	userID, hashedPassword, err := s.db.GetUserByEmail(req.Msg.Email)
	if err == sql.ErrNoRows {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("invalid credentials"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Msg.Password)); err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid credentials"))
	}

	accessToken, err := generateToken(userID, req.Msg.Email, 15*time.Minute)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	refreshToken, err := generateToken(userID, req.Msg.Email, 7*24*time.Hour)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&authv1.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}), nil
}

func (s *AuthService) ValidateToken(ctx context.Context, req *connect.Request[authv1.ValidateTokenRequest]) (*connect.Response[authv1.ValidateTokenResponse], error) {
	token, err := jwt.Parse(req.Msg.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return connect.NewResponse(&authv1.ValidateTokenResponse{
			Valid: false,
		}), nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return connect.NewResponse(&authv1.ValidateTokenResponse{
			Valid: false,
		}), nil
	}

	return connect.NewResponse(&authv1.ValidateTokenResponse{
		Valid:  true,
		UserId: claims["user_id"].(string),
		Email:  claims["email"].(string),
	}), nil
}

func generateToken(userID, email string, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(duration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
