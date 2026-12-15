package dao

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type ProductDao struct {
	db    *gorm.DB
	cache *redis.Client
}

func NewProductDao(db *gorm.DB, cache *redis.Client) repo.ProductRepository {
	return &ProductDao{
		db:    db,
		cache: cache,
	}
}

func (dao *ProductDao) Save(product *e.Product) error {
	productModel := m.FromEntityProduct(product)
	if err := dao.db.Create(productModel).Error; err != nil {
		return err
	}
	product.ID = int(productModel.ID)
	return nil
}

func (dao *ProductDao) Update(product *e.Product) error {
	productModel := m.FromEntityProduct(product)
	if err := dao.db.Save(productModel).Error; err != nil {
		return err
	}
	*product = productModel.ToEntity()
	return nil
}

func (dao *ProductDao) Delete(productID int) error {
	var productModel m.Product
	if err := dao.db.First(&productModel, productID).Error; err != nil {
		return err
	}
	return dao.db.Delete(&productModel).Error
}

func (dao *ProductDao) List() ([]*e.Product, error) {
	var products []m.Product
	if err := dao.db.
		Preload("Category").
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Order("sort_order ASC, id ASC").
		Find(&products).Error; err != nil {
		return nil, err
	}

	return dao.hydrateProducts(products)
}

func (dao *ProductDao) ListByCategoryID(categoryID int) ([]*e.Product, error) {
	var products []m.Product
	if err := dao.db.
		Where("category_id = ?", categoryID).
		Preload("Category").
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Order("sort_order ASC, id ASC").
		Find(&products).Error; err != nil {
		return nil, err
	}

	return dao.hydrateProducts(products)
}

func (dao *ProductDao) FindByID(productID int) (*e.Product, error) {
	var productModel m.Product
	if err := dao.db.
		Preload("Category").
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		First(&productModel, productID).Error; err != nil {
		return nil, err
	}

	hydrated, err := dao.hydrateProducts([]m.Product{productModel})
	if err != nil {
		return nil, err
	}
	return hydrated[0], nil
}

func (dao *ProductDao) FindByItemCode(itemCode string) (*e.Product, error) {
	var productModel m.Product
	if err := dao.db.
		Preload("Category").
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Where("item_code = ?", itemCode).
		First(&productModel).Error; err != nil {
		return nil, err
	}

	hydrated, err := dao.hydrateProducts([]m.Product{productModel})
	if err != nil {
		return nil, err
	}
	return hydrated[0], nil
}

func (dao *ProductDao) FindVariantByID(variantID int) (*e.ProductVariant, error) {
	var variantModel m.ProductVariant
	if err := dao.db.
		Preload("Product").
		Preload("Product.Category").
		First(&variantModel, variantID).Error; err != nil {
		return nil, err
	}

	groupsByVariant, err := loadModifierGroupsForVariants(dao.db, []uint{variantModel.ID})
	if err != nil {
		return nil, err
	}

	ent := variantModel.ToEntityWithProduct()
	ent.ModifierGroups = groupsByVariant[variantModel.ID]
	return &ent, nil
}

func (dao *ProductDao) ListSchedules() (map[string]e.StoreSchedule, error) {
	var schedules []m.StoreSchedule
	if err := dao.db.Find(&schedules).Error; err != nil {
		return nil, err
	}
	res := make(map[string]e.StoreSchedule, len(schedules))
	for _, s := range schedules {
		res[s.ScheduleKey] = s.ToEntity()
	}
	return res, nil
}

func (dao *ProductDao) hydrateProducts(products []m.Product) ([]*e.Product, error) {
	variantIDs := make([]uint, 0)
	for _, p := range products {
		for _, v := range p.Variants {
			variantIDs = append(variantIDs, v.ID)
		}
	}

	groupsByVariant, err := loadModifierGroupsForVariants(dao.db, variantIDs)
	if err != nil {
		return nil, err
	}

	result := make([]*e.Product, 0, len(products))
	for _, p := range products {
		ent := p.ToEntity()
		for i := range ent.Variants {
			ent.Variants[i].ModifierGroups = groupsByVariant[uint(ent.Variants[i].ID)]
		}
		result = append(result, &ent)
	}
	return result, nil
}

// loadModifierGroupsForVariants 批量加载规格绑定的修饰组及选项，严格按 variant_modifier_groups.sort_order 排序。
func loadModifierGroupsForVariants(db *gorm.DB, variantIDs []uint) (map[uint][]e.ModifierGroup, error) {
	res := make(map[uint][]e.ModifierGroup)
	if len(variantIDs) == 0 {
		return res, nil
	}

	var bindings []m.VariantModifierGroup
	if err := db.
		Where("variant_id IN ?", variantIDs).
		Order("sort_order ASC, modifier_group_id ASC").
		Find(&bindings).Error; err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return res, nil
	}

	groupIDSet := make(map[uint]struct{}, len(bindings))
	groupIDs := make([]uint, 0, len(bindings))
	for _, b := range bindings {
		if _, ok := groupIDSet[b.ModifierGroupID]; !ok {
			groupIDSet[b.ModifierGroupID] = struct{}{}
			groupIDs = append(groupIDs, b.ModifierGroupID)
		}
	}

	var groups []m.ModifierGroup
	if err := db.
		Preload("Options", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("sort_order ASC, id ASC")
		}).
		Where("id IN ?", groupIDs).
		Find(&groups).Error; err != nil {
		return nil, err
	}

	groupMap := make(map[uint]e.ModifierGroup, len(groups))
	for _, g := range groups {
		groupMap[g.ID] = g.ToEntity()
	}

	for _, b := range bindings {
		g, ok := groupMap[b.ModifierGroupID]
		if !ok {
			continue
		}
		g.SortOrder = b.SortOrder
		res[b.VariantID] = append(res[b.VariantID], g)
	}
	return res, nil
}
