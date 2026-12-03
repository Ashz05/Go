package main;
import ("fmt")

/*
Go Operators

The operators are used to perform operations on variables and values, 
the + operators add together two values,
*/

func arithemeticOperator(){
	var num1 = 1; 
	var num2 = 2; 

	fmt.Println("Add: ", num1 + num2);
	fmt.Println("Subtract: ", num1 - num2);
	fmt.Println("Division: ", num1 / num2);
	fmt.Println("Modulus: ", num1 % num2);
	fmt.Println("Multiplication: ", num1 * num2);
	num1++; 
	fmt.Println("Increament: ",num1);
	num1--; 
	fmt.Println("Decreament: ",num1);
}

func assignmentOperator(){
	var num int; 

	num += 5; 
	fmt.Println("Addition Assignment: ",num);

	num -= 2; 
	fmt.Println("Subtraction Assignment: ",num);

	num %= 2;
	fmt.Println("Division Assignment: ",num);

	num *= 2; 
	fmt.Println("Multiplictin Assignment: ",num);
}

func comparisonOperator(){
	var num1 = 1;
	var num2 = 2; 

	fmt.Println("Num1 Greater?: ",num1 > num2);
	fmt.Println("Num1 Greater than Equal to?: ",num1 >= num2);

	fmt.Println("Num1 Lesser?: ",num1 < num2);
	fmt.Println("Num1 Lesser than equal?: ",num1 < num2);

	fmt.Println("Num1 is Not Equal?: ",num1 != num2);
	fmt.Println("Num1 is equal to: ",num1 == num2);
}

func logicalOperators(){
	//used to check condition true or false 
	//example : and(&&) or(||) not(!)
	var isActive bool = true; 
	var isLoggedin bool = false;

	var isAdmin bool = false;
	var isUser bool = true; 

	if isActive || !isLoggedin{
		fmt.Println("User is not active");
	}else{
		fmt.Println("User is active");
	}


	if isAdmin && isUser {
		fmt.Println("User has Dev Access");
	}else if isAdmin && !isUser {
		fmt.Println("User has Admin Access:");
	}else if !isAdmin && isUser{
		fmt.Println("User is a Default User!");;
	}else{
		fmt.Println("User has No Access!");
	}
}
func main(){
	arithemeticOperator();
	assignmentOperator();

	comparisonOperator();
	logicalOperators();
}