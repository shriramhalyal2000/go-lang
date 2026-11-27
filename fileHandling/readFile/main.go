package main

import (
	"errors"
	"fmt"
	"os"
)

// takes in file path and returns if file exists or not or error

func fileExist(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, err // because outputs bool or error
}

func main() {
	fmt.Println("File handling")
	target_file := "readme"
	content, err := os.ReadFile(target_file)
	if err != nil {
		fmt.Println("Error! in finding file")
		return
	}
	fmt.Println("This reads readme file\n", string(content))
	fmt.Println("---------------------------------")

	isExist, err := fileExist(target_file)
	fmt.Println("File status is", isExist)
	fmt.Println("---------------------------------")
	filePath := "data.txt"
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Error!, file not found", filePath)
		return
	}
	fmt.Println("The file contents are:\n", string(data))
}
