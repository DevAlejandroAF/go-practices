package bank

import "fmt"

type BankAccount struct {
	accountHolder string
	balance       float64
}

func NewBankAccount(accountHolder string, balance float64) *BankAccount {
	return &BankAccount{
		accountHolder: accountHolder,
		balance:       balance,
	}
}

func (b *BankAccount) Deposit(amount float64) {
	if amount > 0 {
		b.balance += amount
		fmt.Printf("Su déposito de %f fue exitoso!\n", amount)
	} else {
		fmt.Println("[!] El monto ingresado no es correcto.")
	}
}

func (b *BankAccount) withdraw(amount float64) {
	if amount > 0 && amount <= b.balance {
		b.balance -= amount
		fmt.Printf("Su retiro por %f fue exitoso!\n", amount)
	} else {
		fmt.Println("[!] Fondos insuficientes o monto invalido")
	}
}

func (b *BankAccount) displayBalance() {
	fmt.Printf("Saldo: %f\n", b.balance)
}
