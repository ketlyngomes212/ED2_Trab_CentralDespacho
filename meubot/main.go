package main

//main.go configura os buffers de entrada e saída e chama o ínicio em protocolo.go

import (
	"bufio"
	"os"
)

func main() {

	leitor = bufio.NewScanner(os.Stdin)
	leitor.Buffer(make([]byte, 64*1024), 16*1024*1024)
	escritor = bufio.NewWriter(os.Stdout)

	iniciar()
}
