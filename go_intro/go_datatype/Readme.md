## Go Data Types

Data type is an important concept in programming. Data type specifies the size and type of variable values.

Go is statically typed, meaning that once a variable type is defined, it can only store data of that type.

Go has three basic data types:

* **bool** : represents a boolean value and is either true or false
* **Numeric** : represents integer types, floating point values,
  and complex types
* **string** : represents a string value

### Example

  This example shows some of the different data types in Go:

```Go
package main
import "fmt"

func main() {
  var a bool = true     // Boolean
  var b int = 5         // Integer
  var c float32 = 3.14  // Floating point number
  var d string = "Hi!"  // String

  fmt.Println("Boolean: ", a)
  fmt.Println("Integer: ", b)
  fmt.Println("Float:   ", c)
  fmt.Println("String:  ", d)
}
```

Go has five keywords/types of signed integers:

| Type      | Size                                                                       | Range                                                                                                          |
| --------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `int`   | Depends on platform:32 bits in 32 bit systems and64 bit in 64 bit systems | -2147483648 to 2147483647 in 32 bit systems and -9223372036854775808 to 9223372036854775807 in 64 bit systems |
| `int8`  | 8 bits/1 byte                                                              | -128 to 127                                                                                                    |
| `int16` | 16 bits/2 byte                                                             | -32768 to 32767                                                                                                |
| `int32` | 32 bits/4 byte                                                             | -2147483648 to 2147483647                                                                                      |
| `int64` | 64 bites/8 byte                                                            | -9223372036854775808 to 9223372036854775807                                                                    |

## Go Float Data Types

The float data types are used to store positive and negative numbers with a decimal point,
like 35.3, -2.34, or 3597.34987.

The float data type has two keywords:

| Type        | Size    | Range                   |
| ----------- | ------- | ----------------------- |
| `float32` | 32 bits | -3.4e+38 to 3.4e+38.    |
| `float64` | 64 bits | -1.7e+308 to +1.7e+308. |

**Tip:** The default type for float is ` float64`. If you
do not specify a type, the type will be `float64`.


## String Data Type

The `string` data type is used to store a
sequence of characters (text). String values must be surrounded by double
quotes:

### Example

```
package main
import "fmt"


func main() {
  var txt1 string = "Hello!"
  var txt2 string
  txt3 := "World 1"

  fmt.Printf("Type: %T, value: %v\n", txt1, txt1)
  fmt.Printf("Type: %T, value: %v\n", txt2, txt2)
  fmt.Printf("Type: %T, value: %v\n", txt3, txt3)
}
```


---
