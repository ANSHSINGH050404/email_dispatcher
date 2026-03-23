package main

import (
	"fmt"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {

	recipientsChannel := make(chan Recipient, 100)
	var wg sync.WaitGroup

	workerCount := 5
	// 1. Start workers first
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientsChannel, &wg)
	}

	// 2. Load emails synchronously and handle potential errors
	err := LoadEmails("emails.csv", recipientsChannel)
	if err != nil {
		fmt.Println("Error loading emails:", err)
	}

	// 3. Wait for all workers to finish processing
	wg.Wait()
	fmt.Println("All emails dispatched successfully!")

}
