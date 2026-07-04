package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SupplierListFilter filters suppliers for admin review and management.
type SupplierListFilter struct {
	Page     int
	PageSize int
	Status   string
	Keyword  string
}

// SupplierProductAccess combines a granted product with its permission flags.
type SupplierProductAccess struct {
	Product    models.Product
	Permission models.SupplierProductPermission
}

// SupplierRepository stores supplier accounts and product permissions.
type SupplierRepository interface {
	Create(supplier *models.Supplier) error
	Update(supplier *models.Supplier) error
	GetByID(id uint) (*models.Supplier, error)
	GetByUsername(username string) (*models.Supplier, error)
	GetByEmail(email string) (*models.Supplier, error)
	GetByPhone(phone string) (*models.Supplier, error)
	FindByLogin(login string) (*models.Supplier, error)
	List(filter SupplierListFilter) ([]models.Supplier, int64, error)
	UpsertProductPermission(permission *models.SupplierProductPermission) error
	GetProductPermission(supplierID, productID uint) (*models.SupplierProductPermission, error)
	ListProductPermissions(supplierID uint) ([]models.SupplierProductPermission, error)
	ListAuthorizedProducts(supplierID uint, page, pageSize int) ([]SupplierProductAccess, int64, error)
	Transaction(fn func(tx *gorm.DB) error) error
	WithTx(tx *gorm.DB) *GormSupplierRepository
}

// GormSupplierRepository is the GORM supplier repository implementation.
type GormSupplierRepository struct {
	BaseRepository
}

// NewSupplierRepository creates a supplier repository.
func NewSupplierRepository(db *gorm.DB) *GormSupplierRepository {
	return &GormSupplierRepository{BaseRepository: BaseRepository{db: db}}
}

// WithTx binds the repository to a transaction.
func (r *GormSupplierRepository) WithTx(tx *gorm.DB) *GormSupplierRepository {
	if tx == nil {
		return r
	}
	return &GormSupplierRepository{BaseRepository: BaseRepository{db: tx}}
}

func (r *GormSupplierRepository) Create(supplier *models.Supplier) error {
	return r.db.Create(supplier).Error
}

func (r *GormSupplierRepository) Update(supplier *models.Supplier) error {
	return r.db.Save(supplier).Error
}

func (r *GormSupplierRepository) GetByID(id uint) (*models.Supplier, error) {
	if id == 0 {
		return nil, nil
	}
	var supplier models.Supplier
	if err := r.db.First(&supplier, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &supplier, nil
}

func (r *GormSupplierRepository) GetByUsername(username string) (*models.Supplier, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		return nil, nil
	}
	var supplier models.Supplier
	if err := r.db.Where("LOWER(username) = ?", username).First(&supplier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &supplier, nil
}

func (r *GormSupplierRepository) GetByEmail(email string) (*models.Supplier, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, nil
	}
	var supplier models.Supplier
	if err := r.db.Where("LOWER(email) = ?", email).First(&supplier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &supplier, nil
}

func (r *GormSupplierRepository) GetByPhone(phone string) (*models.Supplier, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return nil, nil
	}
	var supplier models.Supplier
	if err := r.db.Where("phone = ?", phone).First(&supplier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &supplier, nil
}

func (r *GormSupplierRepository) FindByLogin(login string) (*models.Supplier, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	if login == "" {
		return nil, nil
	}
	var supplier models.Supplier
	if err := r.db.Where("LOWER(username) = ? OR LOWER(email) = ? OR phone = ?", login, login, login).First(&supplier).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &supplier, nil
}

func (r *GormSupplierRepository) List(filter SupplierListFilter) ([]models.Supplier, int64, error) {
	query := r.db.Model(&models.Supplier{})
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("username LIKE ? OR email LIKE ? OR phone LIKE ? OR display_name LIKE ?", like, like, like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = applyPagination(query, filter.Page, filter.PageSize)
	var suppliers []models.Supplier
	if err := query.Order("id DESC").Find(&suppliers).Error; err != nil {
		return nil, 0, err
	}
	return suppliers, total, nil
}

func (r *GormSupplierRepository) UpsertProductPermission(permission *models.SupplierProductPermission) error {
	if permission == nil || permission.SupplierID == 0 || permission.ProductID == 0 {
		return errors.New("invalid supplier product permission")
	}
	now := time.Now()
	if permission.CreatedAt.IsZero() {
		permission.CreatedAt = now
	}
	permission.UpdatedAt = now
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "supplier_id"}, {Name: "product_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"can_view_total_stock",
			"can_add_stock",
			"can_delete_own_stock",
			"can_view_own_stock_detail",
			"can_handle_after_sale",
			"can_view_full_card",
			"granted_by",
			"updated_at",
			"deleted_at",
		}),
	}).Create(permission).Error
}

func (r *GormSupplierRepository) GetProductPermission(supplierID, productID uint) (*models.SupplierProductPermission, error) {
	if supplierID == 0 || productID == 0 {
		return nil, nil
	}
	var permission models.SupplierProductPermission
	if err := r.db.Where("supplier_id = ? AND product_id = ?", supplierID, productID).First(&permission).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &permission, nil
}

func (r *GormSupplierRepository) ListProductPermissions(supplierID uint) ([]models.SupplierProductPermission, error) {
	if supplierID == 0 {
		return []models.SupplierProductPermission{}, nil
	}
	var permissions []models.SupplierProductPermission
	if err := r.db.Where("supplier_id = ?", supplierID).Order("product_id ASC").Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *GormSupplierRepository) ListAuthorizedProducts(supplierID uint, page, pageSize int) ([]SupplierProductAccess, int64, error) {
	if supplierID == 0 {
		return []SupplierProductAccess{}, 0, nil
	}
	query := r.db.Model(&models.SupplierProductPermission{}).
		Joins("JOIN products ON products.id = supplier_product_permissions.product_id AND products.deleted_at IS NULL").
		Where("supplier_product_permissions.supplier_id = ?", supplierID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = applyPagination(query, page, pageSize)
	var permissions []models.SupplierProductPermission
	if err := query.
		Preload("Product").
		Preload("Product.Category").
		Preload("Product.SKUs", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order DESC, id ASC")
		}).
		Order("supplier_product_permissions.created_at DESC, supplier_product_permissions.id DESC").
		Find(&permissions).Error; err != nil {
		return nil, 0, err
	}
	result := make([]SupplierProductAccess, 0, len(permissions))
	for _, permission := range permissions {
		if permission.Product.ID == 0 {
			continue
		}
		result = append(result, SupplierProductAccess{
			Product:    permission.Product,
			Permission: permission,
		})
	}
	return result, total, nil
}
