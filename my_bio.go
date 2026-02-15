package main

import "fmt"

func main() {
	var my string
	fmt.Println("Enter 'Hello' to show my bio : ")
	fmt.Scanln(&my)
	if my == "Hello" || my == "hello" {
		fmt.Println("---------MY BIO---------")
		fmt.Println("I am Rohit Prakash.")
		fmt.Println("I am Computer Applications Student and an aspiring Software Developer.")
		fmt.Println("I know Programming Languages and Databases to creating projects.")
		fmt.Println("Learning AI/ML and Data Visualization")
		fmt.Println("Github : rohitprakash-bireena")
		fmt.Println("Doing Internship : Bireena Info Tech")
		fmt.Println("Projects : Bireena Medico and Aagaj Foundation")
	} else {
		fmt.Println("Invalid Input! Please Enter 'Hello' or 'hello'")
	}

}
