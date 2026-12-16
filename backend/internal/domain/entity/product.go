package entity

type Product struct {
	ID           int
	ItemCode     string
	CategoryID   int
	Category     Category
	Name         string
	Description  string
	Translations TranslationsMap
	ImageURL     string
	IsFeatured   bool
	Badge        string
	IsUpsell     bool
	IsSpicy      bool
	IsAvailable  bool
	SortOrder    int
	Variants     []ProductVariant
}

// DefaultVariant 返回商品的默认规格；若未显式标记则回退到首个规格。
func (p Product) DefaultVariant() *ProductVariant {
	for i := range p.Variants {
		if p.Variants[i].IsDefault {
			return &p.Variants[i]
		}
	}
	if len(p.Variants) > 0 {
		return &p.Variants[0]
	}
	return nil
}
