package main;
import "fmt";

//GO naming rules 

//GO variable names:

/*
A variable name must start with a letter or an underscore character (_)
A variable name cannot start with a digit
A variable name can only contain alpha-numeric characters and underscores (a-z, A-Z, 0-9, and _ )
Variable names are case-sensitive (age, Age and AGE are three different variables)
There is no limit on the length of the variable name
A variable name cannot contain spaces
The variable name cannot be any Go keywords
*/

func main(){
	//GO lang mostly uses naming rules like 
	
	//Camel Case:
	var myVariableName = "Jhon";

	//Pascal Case: 
	var employeeFullName = "Jhon Doe";


	//Snake Case: 
	var user_logged_status = true;

	var variable_1 = fmt.Sprintf("Value of myVariableName: %s",myVariableName);
	var variable_2 = fmt.Sprintf("Value of employeeFullName: %s",employeeFullName);
	var variable_3 = fmt.Sprintf("Value of user_logged_status: %t",user_logged_status);

	fmt.Println(variable_1);
	fmt.Println(variable_2);
	fmt.Println(variable_3);
}