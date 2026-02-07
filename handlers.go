package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetBalance(c *gin.Context) {
	id := c.Param("id")
	var user User

	if err := DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func WithdrawFunds(c *gin.Context) {
	var req struct {
		UserID uint  `json:"user_id" binding:"required"`
		Amount int64 `json:"amount" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Amount must be greater than 0"})
		return
	}

	err := DB.Transaction(func(tx *gorm.DB) error {
		var user User

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, req.UserID).Error; err != nil {
			return fmt.Errorf("user not found")
		}

		if user.Balance < req.Amount {
			return fmt.Errorf("insufficient balance")
		}

		user.Balance -= req.Amount
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		return tx.Create(&TransactionRecord{
			UserID: user.ID,
			Amount: req.Amount,
			Type:   "WITHDRAWAL",
		}).Error
	})

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Withdrawal successful"})
}
