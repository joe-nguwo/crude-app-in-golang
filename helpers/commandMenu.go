package helpers

import (
	"fmt"
	"console-based-app/models"
	"bufio"
	"os"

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
				fmt.Println("Input'Enter' to go back to command menu....")
				bufio.NewReader(os.Stdin).ReadBytes('\n')
				ShowCommands()
			case 2:
				var customerId int
				fmt.Println("============")
				fmt.Println("Input Customer ID : ")
				fmt.Scan(&customerId)
				fmt.Println("\nDisplaying Customer with ID ",customerId)
				DisplayCustomerById(customerId, models.Customers)
			
				
			}
		
			
		}

		

	}
	fmt.Println("Thanks for using the app")
}