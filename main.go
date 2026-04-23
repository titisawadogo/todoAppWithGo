package main

import (
	"fmt"
	"net/http"
)

var StringVar1 = "First Time Doing it"
var StringVar2 = "Test Test Test"
var StringVarList = []string{StringVar1, StringVar2}

func main() {
	http.HandleFunc("/", welcome)
	http.HandleFunc("/show-tasks", showStringVarList)
	http.ListenAndServe(":8080", nil)
}

func showStringVarList(writer http.ResponseWriter, request *http.Request) {
	for _, StringV := range StringVarList {
		fmt.Fprintln(writer, StringV)
	}
}

func welcome(writer http.ResponseWriter, request *http.Request) {
	var welcomeMsg = "Welcome to my website!, First Time Using Go!"
	fmt.Fprintln(writer, welcomeMsg)
}
