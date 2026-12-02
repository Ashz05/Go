package main; 
import "fmt";
//GO Variables

/*
int - stores integers (whole number), such as 123 or -123 
float32 - stores floating point number, with decimals, such as 19.99 or -19.99package govariables
string - stores text, such as "Hello, World". String values are surrounded by double quotes 
bool - stores values with two states: true or false 
*/

//Declaring (creating) variable 

//1. with var keyword 

func declaringVariable(){
	var studentId int = 1001;
	var studentName string = "Jhon"; //type inferred 
	studentGrade := "A"; //type inferred 


	fmt.Println(studentId,studentName,studentGrade);
}

func defaultValues(){
	var x int ; 
	var y string; 
	var z float32; 
	var xy bool; 

	//as you can see there are default initialised even after there are no values present in it; 
	//for int - 0, for string - "", for float32 - 0, bool - false(by default);
	fmt.Println(x,y,z,xy)
}

func variableDeclaration(){
	//variable declaration without inital values 
	var employeeID int; 
	var employeeName string; 
	var isEmployeed bool ; 
	var experienceYears int; 
	var domainOfExpertise string; 
	var roleOfEmployee string; 

	employeeID = 1 ;
	employeeName = "Jhon Doe";
	isEmployeed  = true; 
	experienceYears = 5;
	domainOfExpertise = "Software Developer";

	if(experienceYears >= 5){
		roleOfEmployee  = "Senior Position";
		domainOfExpertise = "Senior " + domainOfExpertise; 
	}

	mssg := fmt.Sprintf("{\nEmployeeId : %d,\nEmployeeName : %s,\nEmployeed? : %v,\nExperience : %d,\nDomain: %s,\nPosition: %s\n}",employeeID,employeeName,isEmployeed,experienceYears,domainOfExpertise,roleOfEmployee);
	fmt.Println(mssg);

}

//var and :=(walrus operator) the difference is var can be used outside function and inside function, and walrus operator(:=) is used only inside function; 

var a int; 
// b := "welcome"; throws error : syntax error : non-declaration statement outside function body 
var b = 1; 
var c = 3 
func differenceOfDeclaration(){
	a = 1; 
	value_a := fmt.Sprintf("value of a: %d", a);
	value_b := fmt.Sprintf("value of b: %d", b);
	value_c := fmt.Sprintf("value of c: %d", c);
	fmt.Println(value_a);
	fmt.Println(value_b);
	fmt.Println(value_c);
}


func main(){
	declaringVariable();
	variableDeclaration();
	defaultValues();
	differenceOfDeclaration();
}