package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	fileBytes, err := os.ReadFile("data.json")
	if err != nil {
		log.Fatalln("ReadFile erro: ", err)
	}

	var dataCurrency Currency
	err = json.Unmarshal(fileBytes, &dataCurrency)
	if err != nil {
		log.Fatalln("Unmarshal erro: ", err)
	}

	var value float64
	fmt.Println("Conversor de Moedas")
	fmt.Println("Taxas disponíveis:")
	for r := range dataCurrency.Rates {
		fmt.Println("-", r)
	}

	fmt.Print("Digite a moeda de destino (por ex. USD): ")
	var target string
	_, err = fmt.Scanln(&target)
	if err != nil {
		fmt.Println("Moeda inválida")
	}

	fmt.Print("Digite um valor: ")
	_, err = fmt.Scanln(&value)
	if err != nil {
		fmt.Println("Valor inválido")
	}

	rate, ok := dataCurrency.Rates[target]
	if !ok {
		fmt.Println("Moeda não encontrada")
	} else {
		converted := value * rate
		fmt.Printf("%.2f em %s = %.2f\n", value, target, converted)
	}
}
