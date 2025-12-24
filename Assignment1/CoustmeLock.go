package main

import(
	"fmt"
	"sync/Lock"
)

type Nlock struct{
	N int
	mu mutex
}

func createNLock(amount int) *Nlock{
	&Nlock{
		N: amount
	}
}
