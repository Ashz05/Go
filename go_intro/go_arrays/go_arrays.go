package main ;
import "fmt";

var count int = 0;
var carCollection = [...]string{"","",""};

func carCollections(carName string){
	carCollection[count] = carName; //array are static, it can't expand, so if we want to expand it;
	fmt.Println(carCollection);
}

func accessElement(){ 
	prices := [3]int{1,2,3};

	fmt.Println(prices[0]);
	fmt.Println(prices[1]);	
	fmt.Println(prices[2]); 

}

func changeElement(){
	prices := [5]int{1,2,3,4,5};

	prices[1] = 100; 
	prices[4] = 1000; 

	fmt.Println(prices);
}

func arrayInitialize(){
	arr1 := [5]int{}; //default value of that particular datatype is filled till the length of the array 
	arr2 := [5]int{1,2};
	arr3 := [5]int{1,2,3};

	fmt.Println(arr1);
	fmt.Println(arr2);
	fmt.Println(arr3);
}

func initializeArrayValues(){
	arr1 := [5]int{1:20,2:40};
	fmt.Println(arr1);
}

func lengthOfArray(){
	arr1 := [4]string{"Volvo","BMW","Ford","Mazda"};
	arr2 := [...]int{1,2,3,4,5,6};

	fmt.Printf("Length of array1: %d\n",len(arr1));
	fmt.Printf("Length of array2: %d",len(arr2));
}


func main(){
	//declare an array 
	//in Go, There are two ways to declare 

	//With var keyword 

	var arr1 = [3]int{1,2,3};
	arr2 := [5]int{4,5,6,7,8};

	//declare array: if the length is varied: 

	var arr3 = [...]string{"Welcome","to","Go"}
	arr4 := [...]int{10,20,30};

	// array can't grow in size , so inorder to change the value we need to convert it into slice 
	//for example; 

	slice := append(arr1[:],4,5);

	fmt.Println(arr1);
	fmt.Println(arr2);
	fmt.Println(arr3);
	fmt.Println(arr4);

	fmt.Println(slice);
	carCollections("Ford");

	accessElement();
	changeElement();

	arrayInitialize();
	initializeArrayValues();

	lengthOfArray();
}