package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"runtime"
	"time"
)

type Password struct {
	Alphabet     string
	Increption   string
	Results      chan string
	TotalWorkers int
}

func createPasswordCracker(alphabet, hash string, totalWorkers int) *Password {
	if totalWorkers > len(alphabet) {
		totalWorkers = len(alphabet)
	}

	return &Password{
		Alphabet:     alphabet,
		Increption:   hash,
		Results:      make(chan string, 1),
		TotalWorkers: totalWorkers,
	}
}

// Function to encrypt a password using MD5
func (pass *Password) increptPass(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

// Worker function to generate passwords
func (pass *Password) generatePassword(workerID int) {
	alphabetLen := len(pass.Alphabet)
	passwordIndexes := []int{workerID, 0, 0, 0, 0, 0}
	passwordBytes := make([]byte, 6)

	for {
		for j, idx := range passwordIndexes {
			passwordBytes[j] = pass.Alphabet[idx]
		}
		password := string(passwordBytes)

		if pass.increptPass(password) == pass.Increption {
			pass.Results <- password
			return
		}

		for i := 5; i >= 0; i-- {
			if i == 0 && passwordIndexes[i]+pass.TotalWorkers >= alphabetLen {
				return
			}

			passwordIndexes[i]++

			if passwordIndexes[i] < alphabetLen {
				break
			}
			passwordIndexes[i] = 0
		}
	}
}

func (pass *Password) startBruteForce() {
	for i := 0; i < pass.TotalWorkers; i++ {
		go pass.generatePassword(i)
	}
}

func main() {
	alphabet := "abcdefghijklmnopqrstuvwxyz0123456789"
	hash := "a74277500228f7b4cfa8694098443fc5"

	var cores int = runtime.NumCPU() // ifall man vill använda cores antal men det tar längre tid

	numWorkers := cores

	// Create cracker
	pass := createPasswordCracker(alphabet, hash, numWorkers)

	fmt.Println("Start searching with", pass.TotalWorkers, "workers...")
	start := time.Now() // Start timing

	go pass.startBruteForce()

	// Wait for result
	password := <-pass.Results
	close(pass.Results) // Stäng kanalen här

	elapsed := time.Since(start) // Measure elapsed time

	fmt.Println("Password found:", password)
	fmt.Println("Time taken:", elapsed)
}
