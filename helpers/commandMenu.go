package helpers

import (
	"fmt"
	"console-based-app/models"

)


func CommandMenu(){

	var choice int 
	ShowCommands() 
	fmt.Scan(&choice)
	for  {

		if choice == 0{
			fmt.Println("you entred zero exiting the program")
			break
		} else{
			switch choice {
			case 1:
				DisplayCustomerList(models.Customers)
				//display
				
			}
			fmt.Println("hello")
			break
		}

		

	}
	fmt.Println("Thanks for using the app")
}