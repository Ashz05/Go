package main; 
import "fmt";

//Go Datatypes
/* 
Data type is an important concept in programming. Data type specifies the size and type of variable values. 
Go is statically, typed, meaning that once a variable type is defined, it can only store data of that type.

Go has three basic data types:

	-bool: represents a boolean value and is either true or false 
	-Numeric: represents integer types, floating point values, and complex types 
	-string: represents a string value 

*/
func main(){
	var a bool = true; //Boolean 
	var b int = 5; //Integer 
	var c float32 = 3.14 ;//floating point number(decimal)
	var d string = "Hi!"; //string
	
	fmt.Printf("The Value of a: %t and its type: %T\n",a,a);
	fmt.Printf("The Value of a: %d and its type: %T\n",b,b);
	fmt.Printf("The Value of a: %f and its type: %T\n",c,c);
	fmt.Printf("The Value of a: %s and its type: %T\n",d,d);
}
