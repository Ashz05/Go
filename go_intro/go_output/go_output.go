//GO Output functions 
package main;
import "fmt";

/* 
GO has three functions to output text: 

Print() 
Println() 
Printf()
*/

//The Print() Function 

// The Print() function print its argument with their default format. 

func printFunction(){
	var i ,j string = "Hello" ,"World";

	fmt.Print(i);
	fmt.Print(j);

	fmt.Println();
	//the print() function used to print arguments in the same line, so we want to add new line to the next argument, we just need to use "\n"
	fmt.Print(i, "\n");
	fmt.Print(j, "\n");

}
func printlnFunction(){
	/*
	The Println() Function
	The Println() function is similar to Print() with the difference that a whitespace is added between the arguments, and a newline is added at the end:
	*/
	var i ,j string = "Hello" ,"World";

	fmt.Println(i); //instead of adding \n to Print() function we can just use Println()
	fmt.Println(j);

}
func printfFunction(){
	/*The Printf() Function

	The Printf() function first formats its argument based on the given formatting verb and then prints them.

	Here we will use two formatting verbs:
		%v is used to print the value of the arguments
		%T is used to print the type of the arguments
*/
	var i string = "Hello";
	var j int = 15;

	fmt.Printf("i has value: %v, and type: %T\n",i,i);
	fmt.Printf("j has value: %v, and type: %T",j,j);
}
func main(){
	printFunction();
	printfFunction();
	printlnFunction();
	
}