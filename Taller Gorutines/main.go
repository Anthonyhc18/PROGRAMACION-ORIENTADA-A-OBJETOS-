package main

import "fmt"

func esPar(n int) bool {
	if n < 0 {
		n = -n
	}
	for n > 1 {
		n = n - 2
	}
	return n == 0
}

func maximo(numeros []int, ch chan int) {
	mayor := numeros[0]
	for _, n := range numeros {
		if n > mayor {
			mayor = n
		}
	}
	ch <- mayor
}

func producto(numeros []int, ch chan int) {
	total := 1
	for _, n := range numeros {
		total = total * n
	}
	ch <- total
}

func pares(numeros []int, ch chan int) {
	contador := 0
	for _, n := range numeros {
		if esPar(n) {
			contador = contador + 1
		}
	}
	ch <- contador
}

func main() {
	numeros := []int{4, 7, 2, 9, 6}

	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	go maximo(numeros, chMax)
	go producto(numeros, chProd)
	go pares(numeros, chPares)

	fmt.Println("Lista:", numeros)
	fmt.Println("Máximo:", <-chMax)
	fmt.Println("Producto:", <-chProd)
	fmt.Println("Pares:", <-chPares)
}