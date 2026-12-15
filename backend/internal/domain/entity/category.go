package entity

type Category struct {
	ID           int
	Slug         string
	Name         string
	Description  string
	Translations TranslationsMap
	SortOrder    int
	IsActive     bool
	Products     []Product
}
