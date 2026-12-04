package main; 
import "fmt";

/*
A struct (short for structure) is used to create a collection of member of different data types, into a single variable
While arrays are used to store multiple value of same datatype into a single variable, structs are used to store multiple values of different datatypes into a single value.

A Struct can be useful for grouping data together to create records.
*/

type Person struct{
		name string; 
		age int 
		address string 
		isEmployeed bool 
}

func definePerson(name string ,age int ,address string ,isEmployeed bool) Person {
	var person Person; 

	person.name = name; 
	person.age = age;
	person.address = address; 
	person.isEmployeed = isEmployeed;
	
	// fmt.Printf("{\nName: %v,\nage: %v\naddress: %v\nisEmployeed: %v\n}",name,age,address,isEmployeed);
	return person;
}

func displayPersonDetails(person Person){
	fmt.Printf("{\nName: %v,\nage: %v\naddress: %v\nisEmployeed: %v\n}\n",person.name,person.age,person.address,person.isEmployeed);
}

func changeName(person Person, name string) Person {
	person.name = name;
	fmt.Println("Name has been changed Successfully!");
	return person
}

func changeAge(person Person, age int) Person {
	person.age = age;
	fmt.Println("Age has been changed Successfully!");
	return person
}

func changeAddress(person Person, address string) Person {
	person.address = address;
	fmt.Println("Address has been changed Successfully!");
	return person
}

func changeStatus(person Person, status bool) Person {
	person.isEmployeed = status;
	fmt.Println("Status has been changed Successfully!");
	return person
}


func main(){ 
	person1 := definePerson("Jhon Doe",21,"1st Clover Street",true);
	displayPersonDetails(person1)
	person1 = changeName(person1,"Marco Marston");
	displayPersonDetails(person1);
	person1 = changeAge(person1, 41);
	person1 = changeAddress(person1,"21 Green Field County Street");
	person1 = changeStatus(person1, false);

	displayPersonDetails(person1)

}