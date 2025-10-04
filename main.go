package main
import "fmt"
	
func main() {
	/*
	fmt.Println("Hello World!")

	//Manual type declaration
	var name = "ppbrp"
	fmt.Println(name)

	//Type inference
	age := 20
	fmt.Println(age)

	//Constants
	const Username = "Pongboripat Jangnok"
	fmt.Println(Username)

	//printf data type (printf -> print with format)
	fmt.Printf("type : %T \n", Username)

	//Multiple variable declaration
	firstName , lastName := "Pongboripat" , "Jangnok"
	fmt.Printf("%v %v", firstName , lastName)
	*/
	var option string
	fmt.Print("Choose your Option -> ","1:Deposit , ","2:Withdraw , ","3:Check Balance |")
	fmt.Scanf("%s", &option)
	balance := 1000.00
	var unit float64
	switch option {
	case "1":
		fmt.Println("===== Deposit page =====")
		fmt.Println("Enter amount to deposit : ")
		fmt.Scanf("%f", &unit)
		fmt.Printf("Summary Deposit : +%.2f", unit)
		fmt.Println("Your balance is : ", balance+unit)
	case "2":
		fmt.Println("===== Withdraw page =====")
		fmt.Println("Enter amount to withdraw : ")
		fmt.Scanf("%f", &unit)
		fmt.Printf("Summary Withdraw : +%.2f", unit)
		fmt.Println("Your balance is : ", balance-unit)
	case "3":
		fmt.Println("===== Check Balance page =====")
		fmt.Println("Your balance is : ", balance)
	default:
		fmt.Println("Please choose one option")
	}
}
