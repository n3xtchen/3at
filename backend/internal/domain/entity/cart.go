package entity

type CartItem struct {
	ID        int
	UserID    int
	ProductID int
	Quantity  int
	Product   Product
}
