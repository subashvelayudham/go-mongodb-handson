package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Account struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	AccountNo   string             `bson:"account_no" validate:"required"`
	HolderName  string             `bson:"holder_name" validate:"required"`
	AccountType string             `bson:"account_type" validate:"required"`
	Email       string             `bson:"email" validate:"required"`
	Balance     float64            `bson:"balance" validate:"required"`
	Currency    string             `bson:"currency" validate:"required"`
	Status      string             `bson:"status" validate:"required"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

type CreateAccountRequest struct {
	AccountNo   string  `json:"account_no" binding:"required"`
	HolderName  string  `json:"holder_name" binding:"required"`
	AccountType string  `json:"account_type" binding:"required"`
	Email       string  `json:"email" binding:"required,email"`
	Balance     float64 `json:"balance" binding:"required,gte=0"`
	Currency    string  `json:"currency" binding:"required"`
}

type UpdateAccountRequest struct {
	HolderName string  `json:"holder_name"`
	Email      string  `json:"email" binding:"omitempty,email"`
	Balance    float64 `json:"balance" binding:"gte=0"`
	Currency   string  `json:"currency"`
	Status     string  `json:"status"`
}

type AccountResponse struct {
	ID          string    `json:"id"`
	AccountNo   string    `json:"account_no"`
	HolderName  string    `json:"holder_name"`
	AccountType string    `json:"account_type"`
	Email       string    `json:"email"`
	Balance     float64   `json:"balance"`
	Currency    string    `json:"currency"`
	Status      string    `bson:"status"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}
