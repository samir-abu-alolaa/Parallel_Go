package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math"
	"time"
)

const passwordLength = 6
const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
const alphabetLength = len(alphabet)

type Job struct {
	startIndex int
	endIndex   int
}

// Konverterar ett heltal till ett lösenord baserat på strängen
func numberToPassword(n int) string {
	result := make([]byte, passwordLength)
	for i := passwordLength - 1; i >= 0; i-- {
		result[i] = alphabet[n%alphabetLength]
		n /= alphabetLength
	}
	return string(result)
}

// Skapar en md5-hash från en sträng, tagen från stackoverflow
func createHash(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

// Worker testar lösenord inom sitt tilldelade intervall
func worker(job Job, targetHash string, resultChan chan string, doneChan chan struct{}) {
	for i := job.startIndex; i < job.endIndex; i++ {
		select {
		case <-doneChan:
			return // Någon annan har hittat lösenordet
		default:
			passwordGuess := numberToPassword(i)
			if createHash(passwordGuess) == targetHash {
				resultChan <- passwordGuess
				return
			}
		}
	}
}

func main() {
	targetHash := "a74277500228f7b4cfa8694098443fc5"
	numWorkers := 16

	totalPasswords := int(math.Pow(float64(alphabetLength), passwordLength))
	passwordsPerWorker := totalPasswords / numWorkers

	resultChan := make(chan string, 1)
	doneChan := make(chan struct{})

	startTime := time.Now()
	fmt.Println("Start searching with", numWorkers, "workers...")
	// dela sök ömrådet på ett liknande sätt som föreläsningen rekomenderade
	for workerID := 0; workerID < numWorkers; workerID++ {
		startIndex := workerID * passwordsPerWorker
		endIndex := startIndex + passwordsPerWorker
		if workerID == numWorkers-1 {
			endIndex = totalPasswords // ifall antalet är odelbar så tar sista resten
		}
		go worker(Job{startIndex, endIndex}, targetHash, resultChan, doneChan)
	}

	foundPassword := <-resultChan
	close(doneChan)
	totalTime := time.Since(startTime)

	fmt.Println("Password found:", foundPassword)
	fmt.Println("Time taken:", totalTime)
}
