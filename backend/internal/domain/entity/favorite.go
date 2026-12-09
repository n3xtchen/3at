package entity

type Favorite struct {
	ID        int
	UserID    int
	ProductID int
	Product   Product
}
