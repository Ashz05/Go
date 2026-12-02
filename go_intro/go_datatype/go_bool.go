package main

import (
	"fmt"
)

//Go Boolean datatype

//Boolean data type is declared with the bool keyword and can only take the values true or false
//The default value of boolean is false

func boolFunction(){
	//boolean is declared to set true or false 
	//it is mostly used to check and condition and proceed with the result based on the boolean value 

	var isUser bool = true; 
	var isAdmin bool = true; 
	
	if(isUser && !isAdmin){
		fmt.Println("This User has Default access:"); //make sure conditional statement (like else if, else) are mentioned right after the curly bracket!
	}else if(!isUser && isAdmin){
		fmt.Println("This User has Admin Access:");
	}else if(isUser && isAdmin){
		fmt.Println("The User has Super Access (Dev-Access):");
	}else{
		fmt.Println("This User has No Access:");
	}
}

func main(){ 
	boolFunction()
}