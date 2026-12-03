package main; 
import "fmt";


func forLoop(){
	for i := 0; i <= 10; i++{
		fmt.Print(i);
	}
	println();
}

//there is only one loop in go lang when compared to other programming langauges, go lang as only one loop which is for loop 

//control flow statements
//continue statement 
func continueControlFlow(){
	for i := 0 ; i < 10 ; i ++{
		if i == 5{
			continue //pass over the current condition and prints the rest 
		}
		print(i);
	}
	println();
}
//break statement 

func breakControlFlow(){
	for i:= 0; i < 10 ; i++{
		if i == 5{
			break //breaks the loop and exits out when the conditions satisfies 
		}
		fmt.Print(i);
	}
	println()
}
func rangeLoop(){
	fruits := [3]string{"apple","orange","banana"};
	for index,value := range fruits{
		fmt.Printf("%v\t%v\n",index,value);
	}

	//if you want to omit the index value: 
	for _,value := range fruits{
		fmt.Printf("%v\n",value);
	}
}

func nestedLoop(){
	row := [4]int{1,2,3,4};
	column := [4]string{"Apple","Orange","Banana","Pineapple"};

	for i := 0 ; i < len(row); i++{
		fmt.Println(row[i]);
		for j := 0 ; j < len(column) ; j++{
			fmt.Println(column[j]);
		}
	}

}

func main(){
	forLoop();
	continueControlFlow();
	breakControlFlow();
	nestedLoop();
	rangeLoop()
}