package main;
import "fmt";


func switchCases(day int) {
	switch day{
	case 1: 
	fmt.Println("Monday");
	case 2:
		fmt.Println("Tuesday");
	case 3:
		fmt.Println("Wednesday");
	case 4:
		fmt.Println("Thursday");
	case 5:
		fmt.Println("Friday");
	case 6:
		fmt.Println("Saturday");
	case 7:
		fmt.Println("Sunday");
	default:
		fmt.Println("Invalid day")
	}
}

func multiSwitchCases(day int){
	switch day{
	case 1,3,5:
		fmt.Println("Odd Weekday");
	
	case 2,4:
		fmt.Println("Even Weekday");
	
	case 6:
		fmt.Println("Even Weekend");
	case 7:
		fmt.Println("Odd Weekend");
	
	default:
		fmt.Println("Invalid day number:");
	}
}
func main(){
	switchCases(2);
	multiSwitchCases(4)
}