package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"mes/edge-go/internal/audit"
	"mes/edge-go/internal/model"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user account is deactivated")
	ErrNotFound           = errors.New("user not found")
)

type Service struct {
	db        *gorm.DB
	jwtSecret string
	audit     *audit.Service
}

func NewService(db *gorm.DB, jwtSecret string, auditSvc *audit.Service) *Service {
	return &Service{db: db, jwtSecret: jwtSecret, audit: auditSvc}
}

type LoginResponse struct {
	AccessToken  string         `json:"accessToken"`
	RefreshToken string         `json:"refreshToken"`
	User         map[string]any `json:"user"`
}

func (s *Service) Login(ctx context.Context, username, password, ip, ua string) (*LoginResponse, error) {
	var user model.User
	err := s.db.WithContext(ctx).Where("username = ? OR email = ?", username, username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	roles, perms, scopes := s.loadUserClaims(ctx, user.ID)
	accessToken, err := s.signJWT(user.ID, user.Username, user.Email, roles, perms, scopes, "HUMAN")
	if err != nil {
		return nil, err
	}

	rawRefresh := randomTokenHex(32)
	family := uuid.NewString()
	_ = s.db.WithContext(ctx).Create(&model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: hashToken(rawRefresh),
		Family:    family,
		IsRevoked: false,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}).Error

	if s.audit != nil {
		s.audit.Log(ctx, audit.LogInput{
			UserID:     &user.ID,
			Actor:      user.Username,
			Action:     "LOGIN",
			EntityType: "User",
			EntityID:   user.ID,
			IPAddress:  &ip,
			UserAgent:  &ua,
		})
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User: map[string]any{
			"id":          user.ID,
			"username":    user.Username,
			"name":        user.Name,
			"email":       user.Email,
			"roles":       roles,
			"permissions": perms,
			"scopes":      scopes,
		},
	}, nil
}

func (s *Service) Refresh(ctx context.Context, rawToken, ip, ua string) (*LoginResponse, error) {
	if rawToken == "" {
		return nil, ErrInvalidCredentials
	}
	var rt model.RefreshToken
	err := s.db.WithContext(ctx).Where("token_hash = ?", hashToken(rawToken)).First(&rt).Error
	if err != nil || rt.IsRevoked || rt.ExpiresAt.Before(time.Now().UTC()) {
		return nil, ErrInvalidCredentials
	}

	var user model.User
	if err := s.db.WithContext(ctx).Where("id = ?", rt.UserID).First(&user).Error; err != nil || !user.IsActive {
		return nil, ErrInvalidCredentials
	}

	newRefresh := randomTokenHex(32)
	newHash := hashToken(newRefresh)
	_ = s.db.WithContext(ctx).Model(&rt).Updates(map[string]any{
		"is_revoked":  true,
		"replaced_by": newHash,
	}).Error
	_ = s.db.WithContext(ctx).Create(&model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: newHash,
		Family:    rt.Family,
		IsRevoked: false,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}).Error

	roles, perms, scopes := s.loadUserClaims(ctx, user.ID)
	accessToken, err := s.signJWT(user.ID, user.Username, user.Email, roles, perms, scopes, "HUMAN")
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefresh,
		User: map[string]any{
			"id":          user.ID,
			"username":    user.Username,
			"name":        user.Name,
			"email":       user.Email,
			"roles":       roles,
			"permissions": perms,
			"scopes":      scopes,
		},
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return s.db.WithContext(ctx).Model(&model.RefreshToken{}).
		Where("token_hash = ?", hashToken(rawToken)).
		Update("is_revoked", true).Error
}

func (s *Service) AuthenticateServiceAccount(ctx context.Context, clientID, clientSecret string) (map[string]any, error) {
	var sa model.ServiceAccount
	if err := s.db.WithContext(ctx).Where("client_id = ?", clientID).First(&sa).Error; err != nil || !sa.IsActive {
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(sa.SecretHash), []byte(clientSecret)); err != nil {
		return nil, ErrInvalidCredentials
	}
	var perms []string
	_ = json.Unmarshal([]byte(sa.Permissions), &perms)
	token, err := s.signJWT(sa.ID, sa.Name, "", []string{"SERVICE_ACCOUNT"}, perms, nil, "SERVICE")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"accessToken": token,
		"tokenType":   "Bearer",
		"expiresIn":   28800,
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, userID string) (map[string]any, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, ErrNotFound
	}
	roles, perms, scopes := s.loadUserClaims(ctx, user.ID)
	return map[string]any{
		"id":          user.ID,
		"username":    user.Username,
		"name":        user.Name,
		"email":       user.Email,
		"isActive":    user.IsActive,
		"roles":       roles,
		"permissions": perms,
		"scopes":      scopes,
	}, nil
}

// Users CRUD
func (s *Service) ListUsers(ctx context.Context) ([]model.User, error) {
	var users []model.User
	err := s.db.WithContext(ctx).Order("username ASC").Find(&users).Error
	return users, err
}

func (s *Service) GetUser(ctx context.Context, id string) (*model.User, error) {
	var u model.User
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&u).Error; err != nil {
		return nil, ErrNotFound
	}
	return &u, nil
}

func (s *Service) CreateUser(ctx context.Context, username, email, password, name, actorID string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var namePtr *string
	if name != "" {
		namePtr = &name
	}
	u := &model.User{
		ID:           uuid.NewString(),
		Username:     username,
		Email:        email,
		Name:         namePtr,
		PasswordHash: string(hash),
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(u).Error; err != nil {
		return nil, err
	}
	if s.audit != nil {
		s.audit.Log(ctx, audit.LogInput{Actor: actorID, Action: "CREATE_USER", EntityType: "User", EntityID: u.ID})
	}
	return u, nil
}

func (s *Service) ResetPassword(ctx context.Context, id, newPassword, actorID string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res := s.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("password_hash", string(hash))
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	if s.audit != nil {
		s.audit.Log(ctx, audit.LogInput{Actor: actorID, Action: "RESET_PASSWORD", EntityType: "User", EntityID: id})
	}
	return res.Error
}

func (s *Service) ToggleUserStatus(ctx context.Context, id string, isActive bool, actorID string) (*model.User, error) {
	res := s.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("is_active", isActive)
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	if s.audit != nil {
		s.audit.Log(ctx, audit.LogInput{Actor: actorID, Action: "TOGGLE_USER_STATUS", EntityType: "User", EntityID: id, NewValues: map[string]any{"isActive": isActive}})
	}
	return s.GetUser(ctx, id)
}

func (s *Service) loadUserClaims(ctx context.Context, userID string) (roles []string, perms []string, scopes []map[string]any) {
	roleSet := make(map[string]struct{})
	permSet := make(map[string]struct{})

	now := time.Now().UTC()
	var assignments []model.RoleAssignment
	_ = s.db.WithContext(ctx).
		Preload("Role.RolePermissions.Permission").
		Preload("ScopeNode").
		Where("user_id = ? AND valid_from <= ? AND (valid_to IS NULL OR valid_to >= ?)", userID, now, now).
		Find(&assignments).Error

	for _, a := range assignments {
		if a.Role != nil {
			roleSet[a.Role.Name] = struct{}{}
			for _, rp := range a.Role.RolePermissions {
				if rp.Permission != nil {
					permSet[rp.Permission.Key] = struct{}{}
				}
			}
		}
		if a.ScopeNode != nil {
			scopes = append(scopes, map[string]any{
				"nodeId": a.ScopeNode.ID,
				"type":   a.ScopeNode.Type,
				"code":   a.ScopeNode.Code,
				"path":   a.ScopeNode.Path,
			})
		}
	}

	var legacy []model.UserRoleAssignment
	_ = s.db.WithContext(ctx).Preload("Role.RolePermissions.Permission").Where("user_id = ?", userID).Find(&legacy).Error
	for _, l := range legacy {
		if l.Role != nil {
			roleSet[l.Role.Name] = struct{}{}
			for _, rp := range l.Role.RolePermissions {
				if rp.Permission != nil {
					permSet[rp.Permission.Key] = struct{}{}
				}
			}
		}
	}

	for r := range roleSet {
		roles = append(roles, r)
	}
	for p := range permSet {
		perms = append(perms, p)
	}
	return roles, perms, scopes
}

func (s *Service) signJWT(sub, username, email string, roles, perms []string, scopes []map[string]any, principalType string) (string, error) {
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"sub":           sub,
		"username":      username,
		"email":         email,
		"roles":         roles,
		"permissions":   perms,
		"scopes":        scopes,
		"principalType": principalType,
		"iat":           now.Unix(),
		"exp":           now.Add(8 * time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(s.jwtSecret))
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomTokenHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
