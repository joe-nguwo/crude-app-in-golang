package helpers

import "fmt"

func Authenticate() bool {

	var userid string;
	var passowrd  int
	fmt.Println("Enter your userName :")
	fmt.Scan(&userid)
	fmt.Println("Enter your password :")
	fmt.Scan(&passowrd)
	if userid == "go" && passowrd == 1234{
	
		return true
	} else {

		return  false
	}
	

	


}