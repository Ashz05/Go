package main

import (
	"fmt"
)

//Go Integer Data Types;

/*
Integer data types are used to store a whole number without decimals like 35, -50 , or 13124912
the integer datatypes has two categories
	-Signed integers - can store both positive and negative values.
	-Unsigned integers - cant store only 0 and positive values

The default type for integer is int. if you do not specify a type, the type will be int.
*/

//Signed Integers
//Signed integers, declared with one of the int keywords ,can store both positive and negative values:


func signedInteger(){
	var x int = 100; 
	var y int = -45000;
	fmt.Printf("Type: %T, value: %v\n",x,x);
	fmt.Printf("Type: %T, value: %v\n",y,y);	
}

func unsignedInteger(){
	var x uint = 500; 
	// var y uint = -4000; //throws error : (untyped int constant) as uint value in variable declaration (overflow);
	var y uint = 4000; 
	fmt.Printf("Type: %T, value: %v\n",x,x);
	fmt.Printf("Type: %T, value: %v\n",y,y);
}

func useIntegerType(){
	// var x int8 = 1000; // cannot use 1000 (untyped int constant) as int8 value in variable declaration (overflows)
	var x int8 = -128;// value from -128 to 127 
	var y int16 = -32768; //value from -32768 to 32767  
	//These values are calcualted: by 2^bits number -> 1 byte = 8 bits //therefore the bit values goes in these datatypes are in-terms of 8 additive 
	// 2 ^ 8 = 256 = if its integer the values goes from negative to positive so it is evenly divided : -128 to 127, like wise in unsigned only positive values so 255 values (value included from 0)
	fmt.Printf("Type: %T, value: %v",x,x);
	fmt.Printf("Type: %T, value: %v",y,y);
}
func main(){
	signedInteger();
	unsignedInteger();
	useIntegerType()
}