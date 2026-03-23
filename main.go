package main

import (
	"sync"
	
)

type Recipient struct {
	Name  string
	Email string
}

func main() {

	recipientsChannel := make(chan Recipient)

	go LoadEmails("emails.csv", recipientsChannel)

	var wg sync.WaitGroup
	workerCount := 5
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientsChannel, &wg)
	}

	wg.Wait()

}
