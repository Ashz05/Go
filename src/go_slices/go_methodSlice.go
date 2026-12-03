package main;
import "fmt";
//Go Modifying slices 

//Access Elements of a slice
func accessSlice(){
	var slice = []int{1,2,3,4};
	fmt.Println(slice[0]) ;//to access an element from a slice by their index value  
	// fmt.Println(slice[10]) //if the index value is not present, it will throw panic: runtime error : index out of range [10] with length 4 

}

func modifySlice(){
	var slice = []int{1,2,3,4};
	
	//to change an value from a slice 
	slice[0] = 10; //In LHS access the element by the index value and on the rhs give the value which you wanted to change!
	fmt.Println(slice);
}

func appendSlice(){
	myslice1 := []int{1, 2, 3, 4, 5, 6};
	fmt.Printf("myslice1 = %v\n", myslice1);
	fmt.Printf("length = %d\n", len(myslice1));
	fmt.Printf("capacity = %d\n", cap(myslice1));

	myslice1 = append(myslice1, 20, 21);
	fmt.Printf("myslice1 = %v\n", myslice1);
	fmt.Printf("length = %d\n", len(myslice1));
	fmt.Printf("capacity = %d\n", cap(myslice1));
}

func appendTwoSlice(){
	slice1 := []int{1,2,3,4};
	slice2 := []int{5,6,7,8};

	slice1 = append(slice1, slice2...);
	slice3 := append(slice1,slice2...);

	fmt.Println("Slice1 added with slice1: ",slice1);
	fmt.Printf("Slice2: %v\n ",slice2);
	fmt.Println("Slice added: ", slice3);
}

func changeTheLengthOfSlice(){
	slice1 := []int{1,2,3,4,5};
	fmt.Printf("Slice length is: %d\n",len(slice1));
	
	slice1 = slice1[:3] //by slicing the index value we can get a different length of the slice 
	fmt.Printf("Slice length is: %d\n",len(slice1));// length is changed;

	fmt.Println("Length of the slice: ",slice1);
}

func memoryEfficiency(){
	/*
	When using slicce, Go loads all the underlying elements into the memory. 
	if the array is large and you neeed only a few elements, it's better to copy those elements using the copy() functions. 
	the copy function() takes in two slices dest an src, and copies data from src to dest, it returns the numbers of elements copied
	
	
	The copy() function takes two slices 
	*/
	numbers := []int{1,2,3,4,5,6,7,8,9,10,11,12,13,14,15};
	fmt.Printf("Numbers = %v\n",numbers);
	fmt.Printf("length = %v\n", len(numbers));
	fmt.Printf("Capacity = %v\n",cap(numbers));

	neededNumbers := numbers[:len(numbers) - 10];
	copyNumbers := make([]int,len(neededNumbers));
	copy(neededNumbers,copyNumbers);

	fmt.Printf("Numbers = %v\n",copyNumbers);
	fmt.Printf("length = %v\n", len(copyNumbers));
	fmt.Printf("Capacity = %v\n",cap(copyNumbers));
}
func main(){
	accessSlice();
	modifySlice();
	appendSlice();
	appendTwoSlice();

	changeTheLengthOfSlice();
	memoryEfficiency();
}
