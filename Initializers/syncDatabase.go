package Initializers

import (
	"example/jwtProject/models"
	"fmt"
)

func SyncDatabase() {
	err := DB.AutoMigrate(&models.User{})
	if err != nil {
		fmt.Println("failed to make the user in db")
	}
}
