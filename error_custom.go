package main

import "fmt"

type validationError struct {
	Message string
}

func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

func (n *notFoundError) Error() string {
	return n.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &validationError{Message: "Validation Error"}
	} else if id != "Fahreza" {
		return &notFoundError{Message: "Data not found"}
	}

	//tidak ada masalah
	return nil
}

func main() {
	err := SaveData("Fahreza", nil)

	if err != nil {
		//if validationErr, ok := err.(*validationError); ok {
		//	fmt.Println("Validation Error", validationErr.Error())
		//} else if notFoundErr, ok := err.(*notFoundError); ok {
		//	fmt.Println("Not found error", notFoundErr.Error())
		//} else {
		//	fmt.Println("unknown error: ", err.Error())
		//}

		//jika ingin menggunakan switch case
		switch finalError := err.(type) {
		case *validationError:
			fmt.Println("Validation Error", finalError.Error())
		case *notFoundError:
			fmt.Println("Not found error", finalError.Error())
		default:
			fmt.Println("unknown error: ", finalError.Error())
		}
	} else {
		fmt.Println("Berhasil")
	}
}
