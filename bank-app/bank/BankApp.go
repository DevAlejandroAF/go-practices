package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type BankApp struct {
	account BankAccount
	reader  *bufio.Reader
}

func NewBankApp(account BankAccount, reader *bufio.Reader) *BankApp {
	return &BankApp{
		account: account,
		reader:  reader,
	}
}

func (b BankApp) Start() {
	var option int
	for {
		if option != 4 {
			b.displayMenu()
			option = b.getUserOption()
			b.processOption(option)
		} else {
			break
		}
	}
}

func (b BankApp) displayMenu() {
	fmt.Println("\nSeleccione una opción:")
	fmt.Println("1 - Dépositar dinero")
	fmt.Println("2 - Retirar dinero")
	fmt.Println("3 - Mostrar saldo")
	fmt.Println("4 - Salir")
}

func (b *BankApp) getUserOption() int {
	input, err := b.reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}

	option, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		fmt.Println(err)
	}

	return option
}

func (b *BankApp) handleDeposit() {
	fmt.Printf("Ingrese el monto a depositar:\n")
	input, err := b.reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}

	depositAmount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println(err)
	}

	b.account.Deposit(depositAmount)
}

func (b *BankApp) handleWithdrawal() {
	fmt.Printf("Ingrese el monto a retirar:\n")
	input, err := b.reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}

	withdrawAmount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println(err)
	}

	b.account.withdraw(withdrawAmount)
}

func (b *BankApp) processOption(option int) {
	switch option {
	case 1:
		b.handleDeposit()
	case 2:
		b.handleWithdrawal()
	case 3:
		b.account.displayBalance()
	case 4:
		fmt.Println("Gracias por utilizar la aplicación")
	default:
		fmt.Println("[!] Opción incorrecta.")
	}
}
