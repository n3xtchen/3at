package dao

import (
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type CategoryDao struct {
	db *gorm.DB
}

func NewCategoryDao(db *gorm.DB) repo.CategoryRepository {
	return &CategoryDao{db: db}
}

func (dao *CategoryDao) Save(category *e.Category) error {
	categoryModel := m.FromEntityCategory(category)
	if err := dao.db.Create(categoryModel).Error; err != nil {
		return err
	}
	category.ID = int(categoryModel.ID)
	return nil
}

func (dao *CategoryDao) List() ([]*e.Category, error) {
	var categories []m.Category
	if err := dao.db.Order("sort_order ASC, id ASC").Find(&categories).Error; err != nil {
		return nil, err
	}
	entities := make([]*e.Category, 0, len(categories))
	for _, category := range categories {
		categoryEntity := category.ToEntity()
		entities = append(entities, &categoryEntity)
	}
	return entities, nil
}

func (dao *CategoryDao) FindByID(categoryID int) (*e.Category, error) {
	var category m.Category
	if err := dao.db.First(&category, categoryID).Error; err != nil {
		return nil, err
	}
	categoryEntity := category.ToEntity()
	return &categoryEntity, nil
}

func (dao *CategoryDao) Update(category *e.Category) error {
	categoryModel := m.FromEntityCategory(category)
	return dao.db.Save(categoryModel).Error
}

func (dao *CategoryDao) Delete(categoryID int) error {
	return dao.db.Delete(&m.Category{}, categoryID).Error
}
