package model

import "time"

type User struct {
	ID      int64
	IsAdmin bool

	Name         string
	Phone        string
	Email        string
	PasswordHash string

	Balance        int64
	FaceEnrolledAt *time.Time

	CreatedAt time.Time
}

type LoyaltyPointsChange struct {
	ID int64

	UserID int64

	ChangedByUserID   *int64
	ChangedByUserName *string

	Delta         int64
	BalanceBefore int64
	BalanceAfter  int64
	Reason        string

	CreatedAt time.Time
}

type PurchaseHistoryEntry struct {
	ID int64

	UserID int64

	PharmacyID      *int64
	PharmacyName    string
	PharmacyAddress string
	Summary         string
	Status          string
	ItemCount       int
	TotalAmount     int64

	PurchasedAt time.Time
	CreatedAt   time.Time
}
