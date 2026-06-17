package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

var money = 0
var bank = 0
var mtx = sync.Mutex{}

func payHandler(writer http.ResponseWriter, request *http.Request) {
	fmt.Println("HTTP method:", request.Method)
	httpRequestBody, err := io.ReadAll(request.Body)
	if err != nil {
		//"http status codes"
		writer.WriteHeader(http.StatusInternalServerError)
		msg := "Fail to read HTTP body: " + err.Error()
		fmt.Println(msg)
		_, err = writer.Write([]byte(msg))
		if err != nil {
			fmt.Println("Fail to write HTTP body: " + err.Error())
		}
		return
	}
	httpRequestBodyString := string(httpRequestBody)
	paymentAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		msg := "Fail to parse payment amount: " + err.Error()
		fmt.Println(msg)
		_, err = writer.Write([]byte(msg))
		if err != nil {
			fmt.Println("Fail to write HTTP body: " + err.Error())
		}
		return
	}
	mtx.Lock()
	if money >= (paymentAmount) {
		money -= paymentAmount
		msg := "Оплата прошла успешно, остаток на счету: " + strconv.Itoa(money) + "$"
		fmt.Println(msg)
		_, err = writer.Write([]byte(msg))
		if err != nil {
			fmt.Println("Fail to write HTTP response: " + err.Error())
		}
	}
	mtx.Unlock()

}

func saveHandler(writer http.ResponseWriter, request *http.Request) {
	httpRequestBody, err := io.ReadAll(request.Body)
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		msg := "Fail to read HTTP body: " + err.Error()
		fmt.Println(msg)
		_, err := writer.Write([]byte(msg))
		if err != nil {
			fmt.Println("Fail to write HTTP body: " + err.Error())
		}
	}
	httpRequestBodyString := string(httpRequestBody)

	amountToSave, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		msg := "Fail to parse amount: " + err.Error()
		fmt.Println(msg)
		_, err = writer.Write([]byte(msg))
		if err != nil {
			fmt.Println("Fail to write HTTP body: " + err.Error())
		}
		return
	}
	mtx.Lock()
	if money >= amountToSave {
		money -= amountToSave
		bank += amountToSave
		msg := "Деньги переведены на сберегательный счет, объем на счету:" + strconv.Itoa(bank) + "$. "
		fmt.Println(msg)
		msg1 := "Остаток на карте:" + strconv.Itoa(money) + "$. "
		fmt.Println(msg1)
		_, err = writer.Write([]byte(msg))
		if err != nil {
			fmt.Println("Fail to write HTTP response: " + err.Error())
		}
		_, err = writer.Write([]byte(msg1))
		if err != nil {
			fmt.Println("Fail to write HTTP response: " + err.Error())
		}
	}
	mtx.Unlock()

}
func main() {
	money += 50
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err.Error())
		return
	}
}
