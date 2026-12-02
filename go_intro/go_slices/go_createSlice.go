package main; 
import (
	"fmt"
	"slices"
)
//Go Slices 

/*
Slices are similar to arrays , but are more powerful flexible.package goslices
like arrays, slices are also used to store multiple values of the same type in a single variable
However, unlike arrays, the length of a slice can grow and shrink as you see fit. 

in Go, There are several ways to create a slice: 
	-Using the []datatype{values} format
	-Create a slice from an arrys 
	-Using the make() function 
*/

func goSlice(){
	var slice = []int{1,2,3};
	fmt.Println(slice);
}

var carCollection = []string{};
func displayCar(){
	if(len(carCollection) == 0){
		fmt.Println("Car Collection is Empty");
	}else{
		fmt.Println("Car Collections: ",carCollection);
	}
}

func addCar(carName string){
	carCollection = append(carCollection,carName);
	fmt.Println("Car is added to the Collection!")
}

func removeCar(carName string){
	for i := 0 ; i < len(carCollection) ; i++{
		if(carCollection[i] == carName){
			fmt.Println("Car Name found in Collection!")
			carCollection = append(carCollection[:i],carCollection[i+1:]...);
			fmt.Println("Car Name is Removed From Car Collection!");
		}
	}
}

func removeCarBySlice(carName string){
	carCollection = slices.DeleteFunc(carCollection, func(car string) bool{
		if(car == carName){
			fmt.Println("Deleted Car from Car collection!");
			return car == carName; 
		}else{
			fmt.Println("No Car Has Found in Car Collection!");
			return false 
		}
	})
}

func sliceFunction(){

	myslice := []int{1,2,3};
	fmt.Println("Length of the Slice: ", len(myslice));
	fmt.Println("Capacity of the Slice: ", cap(myslice));
}

func arrayToSlice(){
	var myArray = [...]int{1,2,3,4,5};
	myslice := myArray[:];

	fmt.Printf("Value of mySlice: %v and The Type is:%T\n",myslice,myslice);
	myslice = append(myslice, 6,7,8);
	fmt.Printf("Value of mySlice: %v and The Type is:%T\n",myslice,myslice); //as you can see this becomes a slice once we traverse elements from the array to slice; 

}

func sliceWithMakeFunc(){
	sliced := make([]int,15);
	fmt.Println("Slice: ", sliced);

	var i = 0
	for ; i < len(sliced) ; {
		sliced[i] = i + 1;
		i++ ;
	}

	fmt.Println("Slice: ",sliced);
}

func main(){
	// goSlice();
	displayCar();
	addCar("BMW");
	displayCar();
	addCar("Audi");
	displayCar()
	removeCar("Audi");
	displayCar();
	removeCarBySlice("BMW");
	displayCar();

	sliceFunction();
	arrayToSlice();

	sliceWithMakeFunc();
}

