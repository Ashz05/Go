package main; 

import "fmt";


/*
Recursion Functions
Go accepts recursion functions. A function is recursive if it calls itself and reaches a stop condition.
In the following example, testcount() is a function that calls itself. We use the x variable as the data, which increments with 1 (x + 1) every time we recurse. The recursion ends when the x variable equals to 11 (x == 11). 
Example
*/
func testcount(x int) int{
	if(x == 11){
		fmt.Println("Limit Reached!");
		return 0; 
	}
	fmt.Println(x);
	return testcount(x + 1)
}


func factorialOfNumber(number int ) int {
	var factorial int;
	if number == 0{
		return 1; 
	}else{
		factorial = number * factorialOfNumber(number - 1);
		return factorial
	}
}

func main(){
	// fmt.Println(testcount(1));
	fmt.Println(factorialOfNumber(5));
}