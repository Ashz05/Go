package main;
import "fmt";


func ifStatement(){
	/*Use the if statement to specify a block of Go code to be executed if a condition is true.*/
	if 2 > 1 {
		fmt.Println("Greater?: ",true);
	}
}

func ifElseStatement(){
	if 1 > 2{
		fmt.Println("Greater?: ", true);
	}else{
		fmt.Println("Lesser?: ",true);
	}
}

func ifElseIfElseStatement(){
	a := 1;
	b := 2; 
	c := 3; 

	if (a > b) && (a > c){
		fmt.Println("a is greater number: ", a);
	}else if (b > a) && (b > c){
		fmt.Println("b is greater nnumber: ",b);
	}else{
		fmt.Println("C is greater number: ",c);
	}
}

func nestedIfStatement(){
	var score = -1; 
	var grade = "A";

	if (score >= 90) && (score <= 100){
		if grade != "A"{
			grade = "A";
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}else{
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}
	}else if (score >= 80) && (score < 90){
		if grade != "B"{
			grade = "B";
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}else{
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}
	}else if (score > 500) && (score < 80){
		if grade != "C"{
			grade = "C";
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}else{
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}
	}else if (score < 50) && (score >= 0){
		if grade != "F"{
			grade = "F";
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}else{
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}
	}else{
		if grade != "null"{
			grade = "null";
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}else{
			fmt.Printf("Score: %v, Grade: %v",score,grade);
		}
	}

}
func main(){
	ifStatement();
	ifElseStatement();
	ifElseIfElseStatement();
	nestedIfStatement()
}