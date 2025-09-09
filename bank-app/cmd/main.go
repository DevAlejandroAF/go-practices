package main

import (
	"bufio"
	"os"

	"github.com/devalejandroaf/bank-app/bank"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	bankAccount := bank.NewBankAccount("Juan Perez", 1000)
	bankApp := bank.NewBankApp(*bankAccount, reader)
	bankApp.Start()
}
