package entity

type CartItem struct {
	ID                  int
	UserID              int
	VariantID           int
	Variant             ProductVariant
	OptionsHash         string
	SelectedModifiers   []CartModifierSelection
	SpecialInstructions string
	Quantity            int
}
