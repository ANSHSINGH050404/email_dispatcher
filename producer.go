package main

import (
	"encoding/csv"
	"os"
)

func LoadEmails(filename string, ch chan Recipient) error {
	defer close(ch)
	FilePath, err := os.Open(filename)


	if err != nil {
		return err
	}

	defer FilePath.Close()

	r := csv.NewReader(FilePath)

	records, err := r.ReadAll()
	if err != nil {
		return err
	}

	for _, record := range records[1:] {
		

		ch <- Recipient{
			Name: record[0],
			Email: record[1],
		}
	}

	return nil
}
