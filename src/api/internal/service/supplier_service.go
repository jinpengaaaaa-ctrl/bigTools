package service

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	supplierUsernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{2,63}$`)
	supplierPhonePattern    = regexp.MustCompile(`^\+?[0-9][0-9 -]{5,30}$`)
)

// SupplierService handles supplier auth, review, and product permissions.
type SupplierService struct {
	cfg          *config.Config
	supplierRepo repository.SupplierRepository
	productRepo  repository.ProductRepository
}

// NewSupplierService creates a supplier service.
func NewSupplierService(cfg *config.Config, supplierRepo repository.SupplierRepository, productRepo repository.ProductRepository) *SupplierService {
	return &SupplierService{
		cfg:          cfg,
		supplierRepo: supplierRepo,
		productRepo:  productRepo,
	}
}

// SupplierJWTClaims are signed with supplier_jwt, separate from admin/user JWTs.
type SupplierJWTClaims struct {
	SupplierID   uint   `json:"supplier_id"`
	Username     string `json:"username"`
	TokenVersion uint64 `json:"token_version"`
	Typ          string `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

type SupplierRegisterInput struct {
	Username    string
	Email       string
	Phone       string
	Password    string
	DisplayName string
	QQ          string
	Wechat      string
	Remark      string
}

type SupplierLoginResult struct {
	Supplier  *models.Supplier
	Token     string
	ExpiresAt time.Time
}

// SupplierNotActiveError preserves the exact supplier status after credentials
// have been verified, without changing the existing sentinel error contract.
type SupplierNotActiveError struct {
	Status string
}

func (e *SupplierNotActiveError) Error() string {
	return ErrSupplierNotActive.Error()
}

func (e *SupplierNotActiveError) Is(target error) bool {
	return target == ErrSupplierNotActive
}

func SupplierNotActiveStatus(err error) (string, bool) {
	var statusErr *SupplierNotActiveError
	if errors.As(err, &statusErr) {
		return normalizeSupplierStatus(statusErr.Status), true
	}
	return "", false
}

type SupplierListInput struct {
	Page     int
	PageSize int
	Status   string
	Keyword  string
}

type UpdateSupplierInput struct {
	DisplayName string
	Email       string
	Phone       string
	QQ          string
	Wechat      string
	Remark      string
	AdminNote   string
}

type SupplierPermissionInput struct {
	SupplierID            uint
	ProductID             uint
	GrantedBy             uint
	CanViewTotalStock     bool
	CanAddStock           bool
	CanDeleteOwnStock     bool
	CanViewOwnStockDetail bool
	CanHandleAfterSale    bool
	CanViewFullCard       bool
}

func (s *SupplierService) Register(input SupplierRegisterInput) (*models.Supplier, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	if err := s.ensureSupplierRegistrationEnabled(); err != nil {
		return nil, err
	}
	username, err := normalizeSupplierUsername(input.Username)
	if err != nil {
		return nil, err
	}
	email, err := normalizeSupplierEmail(input.Email)
	if err != nil {
		return nil, err
	}
	phone, err := normalizeSupplierPhone(input.Phone)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(s.cfg.Security.PasswordPolicy, input.Password); err != nil {
		return nil, err
	}
	if err := s.ensureSupplierUnique(0, username, email, phone); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	supplier := &models.Supplier{
		Username:     username,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		DisplayName:  strings.TrimSpace(input.DisplayName),
		QQ:           strings.TrimSpace(input.QQ),
		Wechat:       strings.TrimSpace(input.Wechat),
		Remark:       strings.TrimSpace(input.Remark),
		Status:       models.SupplierStatusPendingReview,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if supplier.DisplayName == "" {
		supplier.DisplayName = username
	}
	if err := s.supplierRepo.Create(supplier); err != nil {
		return nil, err
	}
	return supplier, nil
}

func (s *SupplierService) Login(login, password string) (*SupplierLoginResult, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	supplier, err := s.supplierRepo.FindByLogin(login)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$dummyhashtopreventtimingattacksxxxxxxxxxxxxxxxxxx"), []byte(password))
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(supplier.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	status := normalizeSupplierStatus(supplier.Status)
	if status != models.SupplierStatusActive {
		return nil, &SupplierNotActiveError{Status: status}
	}
	token, expiresAt, err := s.GenerateSupplierJWT(supplier)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	supplier.LastLoginAt = &now
	supplier.UpdatedAt = now
	if err := s.supplierRepo.Update(supplier); err != nil {
		return nil, err
	}
	return &SupplierLoginResult{Supplier: supplier, Token: token, ExpiresAt: expiresAt}, nil
}

func (s *SupplierService) GenerateSupplierJWT(supplier *models.Supplier) (string, time.Time, error) {
	if supplier == nil || supplier.ID == 0 {
		return "", time.Time{}, ErrSupplierInvalid
	}
	secret := strings.TrimSpace(s.cfg.SupplierJWT.SecretKey)
	if secret == "" {
		return "", time.Time{}, ErrSupplierInvalid
	}
	expireHours := s.cfg.SupplierJWT.ExpireHours
	if expireHours <= 0 {
		expireHours = 24
	}
	now := time.Now()
	expiresAt := now.Add(time.Duration(expireHours) * time.Hour)
	claims := SupplierJWTClaims{
		SupplierID:   supplier.ID,
		Username:     supplier.Username,
		TokenVersion: supplier.TokenVersion,
		Typ:          TokenTypAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func (s *SupplierService) ParseSupplierJWT(tokenString string) (*SupplierJWTClaims, error) {
	parser := newHS256JWTParser()
	claims := &SupplierJWTClaims{}
	token, err := parser.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.SupplierJWT.SecretKey), nil
	})
	if err != nil {
		return nil, err
	}
	if parsed, ok := token.Claims.(*SupplierJWTClaims); ok && token.Valid {
		return parsed, nil
	}
	return nil, errors.New("invalid supplier token")
}

func (s *SupplierService) GetSupplier(id uint) (*models.Supplier, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	supplier, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrNotFound
	}
	return supplier, nil
}

func (s *SupplierService) ListSuppliers(input SupplierListInput) ([]models.Supplier, int64, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, 0, err
	}
	return s.supplierRepo.List(repository.SupplierListFilter{
		Page:     input.Page,
		PageSize: input.PageSize,
		Status:   strings.TrimSpace(input.Status),
		Keyword:  strings.TrimSpace(input.Keyword),
	})
}

func (s *SupplierService) ApproveSupplier(id, adminID uint) (*models.Supplier, error) {
	return s.updateSupplierReviewStatus(id, models.SupplierStatusActive, adminID, "")
}

func (s *SupplierService) RejectSupplier(id, adminID uint, reason string) (*models.Supplier, error) {
	return s.updateSupplierReviewStatus(id, models.SupplierStatusRejected, adminID, strings.TrimSpace(reason))
}

func (s *SupplierService) DisableSupplier(id uint) (*models.Supplier, error) {
	return s.setSupplierStatus(id, models.SupplierStatusDisabled, true)
}

func (s *SupplierService) EnableSupplier(id uint) (*models.Supplier, error) {
	return s.setSupplierStatus(id, models.SupplierStatusActive, false)
}

func (s *SupplierService) ResetSupplierPassword(id uint, password string) (string, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return "", err
	}
	supplier, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return "", err
	}
	if supplier == nil {
		return "", ErrNotFound
	}
	newPassword := strings.TrimSpace(password)
	if newPassword == "" {
		newPassword, err = GenerateSupplierTemporaryPassword()
		if err != nil {
			return "", err
		}
	}
	if err := validatePassword(s.cfg.Security.PasswordPolicy, newPassword); err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	now := time.Now()
	supplier.PasswordHash = string(hash)
	supplier.TokenVersion++
	supplier.TokenInvalidBefore = &now
	supplier.UpdatedAt = now
	if err := s.supplierRepo.Update(supplier); err != nil {
		return "", err
	}
	return newPassword, nil
}

func (s *SupplierService) UpdateSupplier(id uint, input UpdateSupplierInput) (*models.Supplier, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	supplier, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrNotFound
	}
	email := supplier.Email
	if strings.TrimSpace(input.Email) != "" {
		email, err = normalizeSupplierEmail(input.Email)
		if err != nil {
			return nil, err
		}
	}
	phone := supplier.Phone
	if strings.TrimSpace(input.Phone) != "" {
		phone, err = normalizeSupplierPhone(input.Phone)
		if err != nil {
			return nil, err
		}
	}
	if err := s.ensureSupplierUnique(supplier.ID, supplier.Username, email, phone); err != nil {
		return nil, err
	}
	supplier.Email = email
	supplier.Phone = phone
	supplier.DisplayName = strings.TrimSpace(input.DisplayName)
	supplier.QQ = strings.TrimSpace(input.QQ)
	supplier.Wechat = strings.TrimSpace(input.Wechat)
	supplier.Remark = strings.TrimSpace(input.Remark)
	supplier.AdminNote = strings.TrimSpace(input.AdminNote)
	supplier.UpdatedAt = time.Now()
	if supplier.DisplayName == "" {
		supplier.DisplayName = supplier.Username
	}
	if err := s.supplierRepo.Update(supplier); err != nil {
		return nil, err
	}
	return supplier, nil
}

func (s *SupplierService) UpsertProductPermission(input SupplierPermissionInput) (*models.SupplierProductPermission, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	supplier, err := s.supplierRepo.GetByID(input.SupplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrNotFound
	}
	product, err := s.productRepo.GetAdminByID(uintToString(input.ProductID))
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	permission := &models.SupplierProductPermission{
		SupplierID:            input.SupplierID,
		ProductID:             input.ProductID,
		CanViewTotalStock:     input.CanViewTotalStock,
		CanAddStock:           input.CanAddStock,
		CanDeleteOwnStock:     input.CanDeleteOwnStock,
		CanViewOwnStockDetail: input.CanViewOwnStockDetail,
		CanHandleAfterSale:    input.CanHandleAfterSale,
		CanViewFullCard:       input.CanViewFullCard,
		GrantedBy:             input.GrantedBy,
	}
	if err := s.supplierRepo.UpsertProductPermission(permission); err != nil {
		return nil, err
	}
	return s.supplierRepo.GetProductPermission(input.SupplierID, input.ProductID)
}

func (s *SupplierService) ListProductPermissions(supplierID uint) ([]models.SupplierProductPermission, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	return s.supplierRepo.ListProductPermissions(supplierID)
}

func (s *SupplierService) ListSupplierProducts(supplierID uint, page, pageSize int) ([]repository.SupplierProductAccess, int64, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, 0, err
	}
	supplier, err := s.supplierRepo.GetByID(supplierID)
	if err != nil {
		return nil, 0, err
	}
	if supplier == nil {
		return nil, 0, ErrNotFound
	}
	if strings.ToLower(strings.TrimSpace(supplier.Status)) != models.SupplierStatusActive {
		return nil, 0, ErrSupplierNotActive
	}
	return s.supplierRepo.ListAuthorizedProducts(supplierID, page, pageSize)
}

func (s *SupplierService) GetSupplierProduct(supplierID, productID uint) (*repository.SupplierProductAccess, error) {
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	permission, err := s.supplierRepo.GetProductPermission(supplierID, productID)
	if err != nil {
		return nil, err
	}
	if permission == nil {
		return nil, ErrSupplierPermissionDenied
	}
	product, err := s.productRepo.GetAdminByID(uintToString(productID))
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	return &repository.SupplierProductAccess{Product: *product, Permission: *permission}, nil
}

func (s *SupplierService) updateSupplierReviewStatus(id uint, status string, adminID uint, reason string) (*models.Supplier, error) {
	if status != models.SupplierStatusActive && status != models.SupplierStatusRejected {
		return nil, ErrSupplierStatusInvalid
	}
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	supplier, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrNotFound
	}
	now := time.Now()
	supplier.Status = status
	supplier.ReviewedByAdminID = &adminID
	supplier.ReviewedAt = &now
	supplier.RejectedReason = reason
	supplier.UpdatedAt = now
	if status != models.SupplierStatusActive {
		supplier.TokenVersion++
		supplier.TokenInvalidBefore = &now
	}
	if err := s.supplierRepo.Update(supplier); err != nil {
		return nil, err
	}
	return supplier, nil
}

func (s *SupplierService) setSupplierStatus(id uint, status string, revokeTokens bool) (*models.Supplier, error) {
	if status != models.SupplierStatusActive && status != models.SupplierStatusDisabled {
		return nil, ErrSupplierStatusInvalid
	}
	if err := s.ensureSupplierFeatureEnabled(); err != nil {
		return nil, err
	}
	supplier, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrNotFound
	}
	now := time.Now()
	supplier.Status = status
	supplier.UpdatedAt = now
	if revokeTokens {
		supplier.TokenVersion++
		supplier.TokenInvalidBefore = &now
	}
	if err := s.supplierRepo.Update(supplier); err != nil {
		return nil, err
	}
	return supplier, nil
}

func (s *SupplierService) ensureSupplierFeatureEnabled() error {
	if s == nil || s.cfg == nil || !s.cfg.Features.SupplierPortalEnabled {
		return ErrSupplierFeatureDisabled
	}
	return nil
}

func (s *SupplierService) ensureSupplierRegistrationEnabled() error {
	if s == nil || s.cfg == nil || !s.cfg.Features.SupplierRegistrationEnabled {
		return ErrSupplierRegistrationDisabled
	}
	return nil
}

func (s *SupplierService) ensureSupplierUnique(excludeID uint, username, email, phone string) error {
	if existing, err := s.supplierRepo.GetByUsername(username); err != nil {
		return err
	} else if existing != nil && existing.ID != excludeID {
		return ErrSupplierUsernameExists
	}
	if existing, err := s.supplierRepo.GetByEmail(email); err != nil {
		return err
	} else if existing != nil && existing.ID != excludeID {
		return ErrSupplierEmailExists
	}
	if existing, err := s.supplierRepo.GetByPhone(phone); err != nil {
		return err
	} else if existing != nil && existing.ID != excludeID {
		return ErrSupplierPhoneExists
	}
	return nil
}

func normalizeSupplierUsername(username string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(username))
	if !supplierUsernamePattern.MatchString(normalized) {
		return "", ErrSupplierInvalid
	}
	return normalized, nil
}

func normalizeSupplierEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" {
		return "", ErrInvalidEmail
	}
	if _, err := mail.ParseAddress(normalized); err != nil {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

func normalizeSupplierPhone(phone string) (string, error) {
	normalized := strings.TrimSpace(phone)
	if !supplierPhonePattern.MatchString(normalized) {
		return "", ErrSupplierInvalid
	}
	return normalized, nil
}

func normalizeSupplierStatus(status string) string {
	normalized := strings.ToLower(strings.TrimSpace(status))
	switch normalized {
	case models.SupplierStatusPendingReview, models.SupplierStatusActive, models.SupplierStatusRejected, models.SupplierStatusDisabled:
		return normalized
	default:
		return models.SupplierStatusPendingReview
	}
}

// GenerateSupplierTemporaryPassword returns a one-time password for admin reset responses.
func GenerateSupplierTemporaryPassword() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789_-"
	var b strings.Builder
	b.WriteString("Bt1_")
	for i := 0; i < 20; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}

func uintToString(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}
