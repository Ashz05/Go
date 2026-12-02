package main; 
import "fmt";


//Go Float Data Types:

//The float data types are used to store positive and negative numbers with decimal points, like 35.3, -2.34 or 3451.312412

//float has two keywords 

func main(){
	var x float32 =  123.78123124; //-3.4e+38 to 3.4e+38. 
	var y float32 = 3.4e+32; //-1.7e+308 to +1.7e+308.

	var z float64 = 1.7e+308
 	fmt.Printf("Type: %T, value: %v", z, z);

	fmt.Printf("Type: %T, Value: %.2f\n",x,x);
	fmt.Printf("Type: %T, Value: %.2f",y,y);

}