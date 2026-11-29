// estrategia.go define a jogada de cada ambulância por turno.
package main

//estadoAmb é a memória de uma ambulância entre turnos
type estadoAmb struct {
	alvo             int
	alvoGrave        bool
	alvoValor        int
	alvoX, alvoY     int
	cam              []byte
	pos              int
	esperaX, esperaY int
	rejeitado        int
}

var (
	estados   []estadoAmb
	numAmb    int
	orcamento int
	buffExcl  []int
	buffAux   []byte
)

//orcamentoPorTurno limita o trabalho de caminhos num turno
const orcamentoPorTurno = 400000

//periodoReavaliar decide a cada quantos turnos uma ambulância com alvo comum
//procura um grave melhor
const periodoReavaliar = 2

func iniciarEstados() {
	estados = make([]estadoAmb, numAmb)
	for i := range estados {
		estados[i].alvo = -1
		estados[i].rejeitado = -1
		estados[i].cam = make([]byte, 0, 1024)
	}
	buffExcl = make([]int, 0, 512)
	buffAux = make([]byte, 0, 1024)
}

//alvoValido diz se a ambulância continua com um alvo que vale a pena seguir
func alvoValido(a Ambulancia, e *estadoAmb) bool {
	if e.alvo == -1 || !a.Livre {
		return false
	}
	if a.X != e.esperaX || a.Y != e.esperaY {
		return false
	}
	if e.pos >= len(e.cam) {
		return false
	}
	_, aberto := tab.Buscar(e.alvo) // recolhido ou expirado: saiu da tabela
	return aberto
}

//pesoDoChamado aplica o peso de um chamado grave antes da comparação de taxa
func pesoDoChamado(c Chamado) int {
	if ehGrave(c) {
		return c.Valor * pesoGrave
	}
	return c.Valor
}

//guardarAlvo registra o chamado escolhido no estado da ambulância
func guardarAlvo(a Ambulancia, e *estadoAmb, c Chamado) {
	e.alvo = c.ID
	e.alvoGrave = ehGrave(c)
	e.alvoValor = pesoDoChamado(c)
	e.alvoX, e.alvoY = c.X, c.Y
	e.pos = 0
	e.esperaX, e.esperaY = a.X, a.Y
}

//tentarGrave busca o melhor chamado grave pela AVL, confere o caminho real com A* e
//devolve true se ele rende mais que o alvo atual (valor valorAtual, custo custoAtual)
func tentarGrave(a Ambulancia, turno int, excl []int, e *estadoAmb, temAtual bool, valorAtual, custoAtual int) (Chamado, bool) {
	g, ok := indiceGrave.buscarMelhor(a.X, a.Y, turno, alcanceGrave, excl, tab)
	if !ok {
		return Chamado{}, false
	}
	vg := pesoDoChamado(g)
	dh := distanciaAoHospital(g.X, g.Y)
	estimado := calculaDistancia(g.X, g.Y, a.X, a.Y) + dh + 1
	if temAtual && !maisRentavel(vg, estimado, valorAtual, custoAtual) {
		return Chamado{}, false
	}
	cam, achou := caminhoReal(a.X, a.Y, g.X, g.Y, g.Prazo-turno+1, buffAux)
	buffAux = cam
	if !achou {
		e.rejeitado = g.ID
		return Chamado{}, false
	}
	real := len(cam) + dh + 1
	if temAtual && !maisRentavel(vg, real, valorAtual, custoAtual) {
		return Chamado{}, false
	}
	return g, true
}

//novoAlvo escolhe um chamado e calcula o caminho real até ele
func novoAlvo(a Ambulancia, turno int, atribuidos []int, e *estadoAmb) bool {
	excl := append(buffExcl[:0], atribuidos...)
	defer func() { buffExcl = excl }()

	b, custoB, camB, okB := buscaProxima(a.X, a.Y, turno, excl, e.cam)
	e.cam = camB

	if orcamento > 0 {
		excl = append(excl, e.rejeitado)
		if g, ok := tentarGrave(a, turno, excl, e, okB, pesoDoChamado(b), custoB); ok && (!okB || g.ID != b.ID) {
			e.cam, buffAux = buffAux, e.cam
			guardarAlvo(a, e, g)
			return true
		}
	}
	if okB {
		guardarAlvo(a, e, b)
		return true
	}

	// Nada à vista na BFS usa o índice e confere com A*
	for tentativa := 0; tentativa < 3 && orcamento > 0; tentativa++ {
		c, ok := escolherAlvo(a.X, a.Y, turno, excl)
		if !ok {
			break
		}
		cam, achou := caminhoReal(a.X, a.Y, c.X, c.Y, c.Prazo-turno+1, e.cam)
		e.cam = cam
		if achou {
			guardarAlvo(a, e, c)
			return true
		}
		excl = append(excl, c.ID)
	}
	return false
}

//reavaliar verifica se quem está indo para um chamado comum poderia trocar
//por um chamado grave que renda mais
func reavaliar(a Ambulancia, turno int, atribuidos *[]int, e *estadoAmb) {
	restante := len(e.cam) - e.pos
	custoAtual := restante + distanciaAoHospital(e.alvoX, e.alvoY) + 1
	excl := append(buffExcl[:0], *atribuidos...)
	excl = append(excl, e.rejeitado)
	g, ok := tentarGrave(a, turno, excl, e, true, e.alvoValor, custoAtual)
	buffExcl = excl
	if !ok {
		return
	}
	e.cam, buffAux = buffAux, e.cam
	guardarAlvo(a, e, g)
	*atribuidos = append(*atribuidos, g.ID)
}

//seguirCaminho avança um passo no caminho guardado
func seguirCaminho(a Ambulancia, e *estadoAmb) string {
	if e.pos >= len(e.cam) { // já está em cima do chamado: fica parada para recolher
		e.esperaX, e.esperaY = a.X, a.Y
		return "P"
	}
	d := e.cam[e.pos]
	e.pos++
	e.esperaX = a.X + deltaX[d]
	e.esperaY = a.Y + deltaY[d]
	return nomeDir[d]
}

//proximoMovimento define o movimento da ambulância nesse turno
func proximoMovimento(a Ambulancia, turno int, atribuidos *[]int) string {
	if !a.Livre {
		return moverParaHospital(a.X, a.Y)
	}
	e := &estados[a.ID]
	if e.alvo == -1 {
		if orcamento <= 0 || !novoAlvo(a, turno, *atribuidos, e) {
			return "P"
		}
		*atribuidos = append(*atribuidos, e.alvo)
	} else if !e.alvoGrave && orcamento > 0 && (turno+a.ID)%periodoReavaliar == 0 {
		reavaliar(a, turno, atribuidos, e)
	}
	return seguirCaminho(a, e)
}
