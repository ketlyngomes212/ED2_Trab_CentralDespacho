// graves.go controla os índices de graves e possui a mecânica de escolha do alvo
package main

const alcanceGrave = 200 //raio máximo dos graves (acima disso não é interessante mais)
const pesoGrave = 1      //fator de favorecimento dos graves

var indiceGrave *indiceEspacial

//é quantos chamados abertos (comuns e graves) existem na célula.
//A BFS da ambulância usa isso para saber se vale a pena consultar as AVLs numa célula.
var contaCel []uint16

//inserirNoIndice separa o chamado entre o índice de graves e comuns
func inserirNoIndice(c Chamado) {
	contaCel[c.Y*largMapa+c.X]++
	if ehGrave(c) {
		indiceGrave.Inserir(c)
	} else {
		indice.Inserir(c)
	}
}

//removerDoIndice decide o índice pelo valor do chamado devolvido pela tabela
func removerDoIndice(c Chamado) {
	contaCel[c.Y*largMapa+c.X]--
	if ehGrave(c) {
		indiceGrave.Remover(c)
	} else {
		indice.Remover(c)
	}
}

//escolherAlvo compara o melhor grave com o melhor comum pelo valor por turno gasto
//(ir até o chamado + levar ao hospital)
//A ida usa Manhattan a volta usa a distância real até o hospital
// que já está calculada
func escolherAlvo(ax, ay, turno int, atribuidos []int) (Chamado, bool) {
	g, okG := indiceGrave.buscarMelhor(ax, ay, turno, alcanceGrave, atribuidos, tab)
	c, okC := indice.buscarMelhor(ax, ay, turno, 1<<30, atribuidos, tab)

	if !okG && !okC {
		return Chamado{}, false
	}
	if !okG {
		return c, true
	}
	if !okC {
		return g, true
	}

	custoG := calculaDistancia(g.X, g.Y, ax, ay) + distanciaAoHospital(g.X, g.Y) + 1
	custoC := calculaDistancia(c.X, c.Y, ax, ay) + distanciaAoHospital(c.X, c.Y) + 1

	// valorG/custoG >= valorC/custoC, sem divisão
	if pesoGrave*g.Valor*custoC >= c.Valor*custoG {
		return g, true
	}
	return c, true
}
