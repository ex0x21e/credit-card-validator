package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Bank struct{
	Name string
	BinFrom int
	BinTo int
}


func loadBankData(path string) ([]Bank, error){
	file, err := os.Open(path)
	if err != nil{
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var banks = []Bank{}

	for scanner.Scan(){
		line:= scanner.Text()
		strings.TrimSpace(line)

		if len(line) == 0 {
			continue
		}
		tokens:= strings.Split(line, ",")
		if len(tokens) != 3{
			return nil, fmt.Errorf("invalid line format: %s", line)
		}
		bankName := tokens[0]
		binFrom, err := strconv.Atoi(tokens[1])

		if err != nil{
			return nil, fmt.Errorf("Invalid bin from value: %q: %w", tokens[1], err)
		}
		binTo, err := strconv.Atoi(tokens[2])
		if err != nil{
			return nil, fmt.Errorf("Invalid bin to value: %q: %w", tokens[2], err)
		}

		banks = append(banks, Bank{
			Name: bankName,
			BinFrom: binFrom,
			BinTo: binTo,
		})
	}

	if err := scanner.Err(); err != nil{
		return nil, err
	}

	return banks, nil
}

//helper function
func extractBIN(cardNumber string) (int, error) {
	if len(cardNumber) < 6{
		return 0, fmt.Errorf("card number too short to extract BIN")
	}
	return strconv.Atoi(cardNumber[:6])
}

// returns the bank name
func identifyBank(bin int, banks []Bank) string {
	badResult := "Неизвестный банк"
	for _, bank := range banks{
		if bin >= bank.BinFrom && bin <= bank.BinTo{
			return bank.Name
		}
	}
	return badResult
}

//helper for convert card number to slice of integers
func convertCardNumberToSliceIntegers(cardNumber string) ([]int, error){
	var digits []int
	for _, ch := range cardNumber{
		digit, err := strconv.Atoi(string(ch))
		if err != nil{
			return nil, err
		}

		digits = append(digits, digit)
	}

	return digits, nil
}

func validateLuhn(cardNumber string) bool{
	digits, err := convertCardNumberToSliceIntegers(cardNumber)
	if err != nil{
		return false
	}
	//apply Luhn algorithm

	sum := 0	
	n := len(digits)

	for i := n - 1; i >=0; i --{
		if (n - i) % 2 == 0{
			digits[i] *= 2

			if digits[i] > 9 {
				digits[i] -= 9
			}
		}

		sum += digits[i]
	}
	return sum % 10 == 0
}

func getUserInput() string{
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Введите номер карты: ")
	text, err := reader.ReadString('\n')
	if err != nil{
		log.Fatal(err)
	}
	return strings.TrimSpace(text)
}

func validateInput(cardNumber string) bool{
	if len(cardNumber) < 13 || len(cardNumber) > 19{
		return false
	}

	for _, r := range cardNumber{
		if r < '0' || r > '9'{
			return  false
		}
	}
	return true
}

func main(){

	banks, err := loadBankData("banks.txt")
	if err != nil{
		log.Fatal(err)
	}
	
	for{
		cardNumber := getUserInput()

		if len(cardNumber) == 0{
			fmt.Println("Программа завершена.")
			break
		}

		if !validateInput(cardNumber){
			fmt.Println("Неверный формат номера карты. Попробуйте еще раз.")
			continue
		}

		if !validateLuhn(cardNumber){
			fmt.Println("Неверный номер карты. Попробуйте еще раз.")
			continue
		}


		bin, err := extractBIN(cardNumber)
		if err != nil{
			fmt.Println("Ошибка при извлечении BIN", err)
			continue
		}
		bank := identifyBank(bin, banks)

		fmt.Println("Номер карты валиден! Банк:", bank)
	}
}