package entity

type Category struct {
	ID           int
	Slug         string
	Name         string
	Description  string
	Translations TranslationsMap
	SectionGroup string
	SortOrder    int
	IsActive     bool
	Products     []Product
}
