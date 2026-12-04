package main;
import (
	"fmt"
)

/*
A function is a block of statements that can be used repeatedly in a program 

A Function will not Execute automatically when a ppage loads.const
A Function will be executed by call to the functions
*/ 


var slice = []int{1,2,4,5};
func display_slice(){
	fmt.Printf("The Elements in slice are: %v\n",slice);
}

func add_element_function(value int) []int {
	slice = append(slice, value);
	fmt.Println("Value has been Appended!");
	return slice;
}

//if there are repetitive values then all the repeated values are removed!
func remove_element_function(value int) [] int{
	for i := 0; i < len(slice) ; i++{
		if slice[i] == value{
			slice = append(slice[:i], slice[i+1:]...);
			fmt.Println("Element has been removed!")
		}
	}
	return slice; 
}


func main(){
	add_element_function(1);
	remove_element_function(1);
	display_slice();
}