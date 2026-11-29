package main

//modelo.go contém as representações dos elementos do jogo: chamados,
//ambulâncias e hospitais

type Chamado struct {
	ID    int
	X     int
	Y     int
	Prazo int
	Valor int
}

//MinGrave é o valor mínimo para que um chamado seja considerado grave
const MinGrave = 40

//ehGrave retorna se um chamado é grave ou não
func ehGrave(c Chamado) bool {
	return c.Valor >= MinGrave
}

type Ambulancia struct {
	ID    int
	X     int
	Y     int
	Livre bool
}

type Hospital struct {
	X int
	Y int
}
