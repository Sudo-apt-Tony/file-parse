package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

func readFile(path string, file string) (string, error){
	contents, err := os.Open(filepath.Join(path, file))
	if err != nil{
		return "", err
	}
	defer contents.Close()

	data := make([]byte,100)

	count, err := contents.Read(data)
	if err != nil && err != io.EOF{
		return "", err
	}

	return fmt.Sprintf("read %d bytes: %q\n", count, data[:count]), err
}

func main(){
	pwd, err := os.Getwd()
	if err != nil{
		log.Fatal(err)
	}
	output, err := readFile(pwd, "lorem.txt")
	fmt.Println(output)
}
