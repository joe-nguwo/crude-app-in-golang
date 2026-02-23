package helpers

import (
	"console-based-app/models"
	"fmt"
)


func DisplayCustomerList(customers []models.Customer){

	for _, customer := range customers{
		fmt.Println("customer id",customer.Id)
	}


}

