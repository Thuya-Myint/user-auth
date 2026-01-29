package service

import (
	"context"
	"errors"
	"log"

	"github.com/Thuya-Myint/user-auth/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo  domain.UserRepository
	cache domain.UserCache
}

func NewUserService(repo domain.UserRepository, cache domain.UserCache) *UserService {
	return &UserService{
		repo:  repo,
		cache: cache,
	}
}

func (s *UserService) CreateUser(ctx context.Context, email, password string) (*domain.User, error) {
	// Check if user already exists
	existing, _ := s.repo.GetByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Cache the new user
	if err := s.cache.SetUser(ctx, user); err != nil {
		log.Printf("failed to cache user: %v", err)
	}

	return user, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id bson.ObjectID) (*domain.User, error) {
	// 1. Try cache
	user, err := s.cache.GetUser(ctx, id.Hex())
	if err == nil {
		return user, nil
	}

	// 2. Try DB
	user, err = s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 3. Update cache
	if err := s.cache.SetUser(ctx, user); err != nil {
		log.Printf("failed to cache user: %v", err)
	}

	return user, nil
}
