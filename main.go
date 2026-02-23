package main

import  (
	_"console-based-app/models"
	"console-based-app/helpers"
	"fmt"
	

)

func main() {
	

	authValue := helpers.Authenticate()

	if(authValue){
		fmt.Println(" you are authenticated ")
		helpers.CommandMenu()
	} else{
		fmt.Println("wrong credetials")
	}
	


}
