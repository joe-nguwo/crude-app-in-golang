package helpers

import (
	"fmt"
	"console-based-app/models"
)

func DisplayCustomerById(id int ,Customer  []models.Customer){
	
	for _,customer :=  range Customer{
		if customer.Id == id {
			fmt.Println("ID :",customer.Id)
			fmt.Println("Name :",customer.Name)
			fmt.Println("Address :",customer.Contact)

		} else{
			fmt.Println("Cusomer not Found !!!!!!")
		}

	}

}