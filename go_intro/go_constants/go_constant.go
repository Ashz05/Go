package main; 
import "fmt";

//GO constants:

/*
if a variable should have a fixed value that cannot be changed, you can use the const keyword.
the const keyword declared the variable as "constant", which means that it is unchangeable and read-only
*/


func declaringConst(){
	const PI = 3.14 
	fmt.Println("Value of PI is: ",PI);
}

//there are two types of constants: 

/* 
1.type constants.
2.untyped constants.
*/ 


func typedConstants(){
	const A int = 1 ; //int is a type -> typed constants 
	fmt.Println("Typed Constants: ",A);
}

func untypedConstants(){
	const B = 1; //there is no type -> untyped constantz 
	fmt.Println("UnTyped Constants: ", B);
}

func main(){ 
	const constValue int = 1;
	var varValue int = 1;

	// constValue++; //Error: Cannot assign to constvalue (neither addressable nor a map index expression)
	varValue++; 
	
	fmt.Println("constvalue : ",constValue);
	fmt.Println("varValue: ",varValue);

	declaringConst();

	typedConstants();
	untypedConstants();
}