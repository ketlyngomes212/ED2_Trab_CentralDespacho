// mapa.go possui todas as implementações da Etapa 2, com a grade de bloqueios
// para células impossíveis de acessar e BFS para os hospitais
package main

var (
	largMapa  int
	bloqueado []uint8 // bloqueado[y*largMapa+x] == 1: célula bloqueada
	distHosp  []int16 // distância real até o hospital mais próximo (-1: inalcançável)
)

// Direções: 0 = N, 1 = S, 2 = L, 3 = O.
var deltaX = [4]int{0, 0, 1, -1}
var deltaY = [4]int{-1, 1, 0, 0}
var nomeDir = [4]string{"N", "S", "L", "O"}

//marcarBloqueio marca uma célula como bloqueada e inacessível
func marcarBloqueio(x1, y1, x2, y2 int) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			if x >= 0 && y >= 0 && x < largMapa && y < alturaMapa {
				bloqueado[y*largMapa+x] = 1
			}
		}
	}
}

//calcularDistHospitais realiza uma BFS partindo de todos os hospitais ao mesmo tempo.
//No fim distHosp[célula] é o menor número de movimentos até algum hospital
func calcularDistHospitais() {
	n := largMapa * alturaMapa
	distHosp = make([]int16, n)
	for i := range distHosp {
		distHosp[i] = -1
	}
	fila := make([]int32, 0, n)
	for _, h := range hospitais {
		c := h.Y*largMapa + h.X
		if distHosp[c] == -1 {
			distHosp[c] = 0
			fila = append(fila, int32(c))
		}
	}
	for ini := 0; ini < len(fila); ini++ {
		c := int(fila[ini])
		x, y := c%largMapa, c/largMapa
		d := distHosp[c] + 1
		for k := 0; k < 4; k++ {
			nx, ny := x+deltaX[k], y+deltaY[k]
			if nx < 0 || ny < 0 || nx >= largMapa || ny >= alturaMapa {
				continue
			}
			nc := ny*largMapa + nx
			if bloqueado[nc] == 1 || distHosp[nc] != -1 {
				continue
			}
			distHosp[nc] = d
			fila = append(fila, int32(nc))
		}
	}
}

//distanciaAoHospital devolve a distância entre a célula e o hospital mais próximo
func distanciaAoHospital(x, y int) int {
	d := distHosp[y*largMapa+x]
	if d < 0 {
		return 1 << 20
	}
	return int(d)
}

//moverParHospital devolve a direção de um passo que diminui em 1 a distância
//até o hospital mais próximo
func moverParaHospital(x, y int) string {
	d := distHosp[y*largMapa+x]
	if d <= 0 {
		return "P"
	}
	for k := 0; k < 4; k++ {
		nx, ny := x+deltaX[k], y+deltaY[k]
		if nx < 0 || ny < 0 || nx >= largMapa || ny >= alturaMapa {
			continue
		}
		if distHosp[ny*largMapa+nx] == d-1 {
			return nomeDir[k]
		}
	}
	return "P"
}

//A* trata do caminho real da ambulância até o chamado.
type noBusca struct {
	chave int64 // f na parte alta, (máximo - g) na baixa: menor f, depois maior g
	cel   int32
}

const bitsG = 24
const mascaraG = (1 << bitsG) - 1

const maxExpansoesBusca = 40000 // teto de células expandidas numa busca

var (
	gCusto  []int16 // g de cada célula na busca atual (-1: não visitada)
	paiDir  []uint8 // direção usada para chegar na célula
	tocados []int32 // células visitadas na busca atual (para limpar no fim)
	abertos []noBusca
)

//prepararBusca aloca os arrays do A*
func prepararBusca() {
	n := largMapa * alturaMapa
	gCusto = make([]int16, n)
	for i := range gCusto {
		gCusto[i] = -1
	}
	paiDir = make([]uint8, n)
	tocados = make([]int32, 0, 1<<18)
	abertos = make([]noBusca, 0, 1<<18)
}

//subirAberto e descerAberto funcionam com o heap mínimo de chamados abertos
func subirAberto(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if abertos[i].chave >= abertos[p].chave {
			break
		}
		abertos[i], abertos[p] = abertos[p], abertos[i]
		i = p
	}
}

func descerAberto(i int) {
	n := len(abertos)
	for {
		e := 2*i + 1
		if e >= n {
			break
		}
		m := e
		if e+1 < n && abertos[e+1].chave < abertos[e].chave {
			m = e + 1
		}
		if abertos[m].chave >= abertos[i].chave {
			break
		}
		abertos[i], abertos[m] = abertos[m], abertos[i]
		i = m
	}
}

//empurrarAberto insere um nó na fila de prioridade do A*
func empurrarAberto(f, g int, cel int32) {
	abertos = append(abertos, noBusca{chave: int64(f)<<bitsG | int64(mascaraG-g), cel: cel})
	subirAberto(len(abertos) - 1)
}

//retirarAberto remove o nó de menor chave
func retirarAberto() noBusca {
	topo := abertos[0]
	ultimo := len(abertos) - 1
	abertos[0] = abertos[ultimo]
	abertos = abertos[:ultimo]
	if ultimo > 0 {
		descerAberto(0)
	}
	return topo
}

//deltaCelula devolve a variação do índice de célula ao seguir uma direção,
//utilizada para reconstrução do caminho a partir do destino até a origem
func deltaCelula(d uint8) int {
	switch d {
	case 0:
		return -largMapa
	case 1:
		return largMapa
	case 2:
		return 1
	}
	return -1
}

//caminhoReal procura um caminho mais curto de (sx, sy) até (tx, ty) com no máximo
//limite movimentos. O caminho retorna como uma sequência de direções a seguir
func caminhoReal(sx, sy, tx, ty, limite int, saida []byte) ([]byte, bool) {
	saida = saida[:0]
	inicio := sy*largMapa + sx
	alvo := ty*largMapa + tx
	if inicio == alvo {
		return saida, true
	}
	if limite > 30000 {
		limite = 30000
	}

	abertos = abertos[:0]
	tocados = append(tocados[:0], int32(inicio))
	gCusto[inicio] = 0
	empurrarAberto(calculaDistancia(sx, sy, tx, ty), 0, int32(inicio))

	achou := false
	expansoes := 0
	for len(abertos) > 0 {
		topo := retirarAberto()
		c := int(topo.cel)
		g := int(mascaraG - (topo.chave & mascaraG))
		if g > int(gCusto[c]) {
			continue // entrada velha, a célula já foi alcançada por caminho melhor
		}
		if c == alvo {
			achou = true
			break
		}
		expansoes++
		if expansoes > maxExpansoesBusca {
			break
		}
		x, y := c%largMapa, c/largMapa
		for k := 0; k < 4; k++ {
			nx, ny := x+deltaX[k], y+deltaY[k]
			if nx < 0 || ny < 0 || nx >= largMapa || ny >= alturaMapa {
				continue
			}
			nc := ny*largMapa + nx
			if bloqueado[nc] == 1 {
				continue
			}
			ng := g + 1
			f := ng + calculaDistancia(nx, ny, tx, ty)
			if f > limite {
				continue
			}
			antigo := gCusto[nc]
			if antigo != -1 && int(antigo) <= ng {
				continue
			}
			if antigo == -1 {
				tocados = append(tocados, int32(nc))
			}
			gCusto[nc] = int16(ng)
			paiDir[nc] = uint8(k)
			empurrarAberto(f, ng, int32(nc))
		}
	}

	if achou {
		dist := int(gCusto[alvo])
		if cap(saida) < dist {
			saida = make([]byte, dist)
		} else {
			saida = saida[:dist]
		}
		cur := alvo
		for i := dist - 1; i >= 0; i-- {
			d := paiDir[cur]
			saida[i] = d
			cur -= deltaCelula(d)
		}
	}

	for _, c := range tocados {
		gCusto[c] = -1
	}
	orcamento -= expansoes
	return saida, achou
}

//BFS da ambulância: acha, pela distância REAL, o chamado mais rentável
//entre os mais próximos.

//folgaBusca determina quantos passos extras a BFS continua após achar um chamado,
//permitindo comparações com chamados mais longe mas que possuam maior valor por turno
func folgaBusca(d int) int {
	return folgaBase + d/folgaDiv
}

const folgaBase = 12
const folgaDiv = 2
const maxCelulasBFS = 30000

func maisRentavel(v1, custo1, v2, custo2 int) bool {
	return v1*custo2 > v2*custo1 // v1/custo1 > v2/custo2, sem divisão
}

//buscaProxima faz a BFS da ambulância através da distância real, escolhendo o
//melhor candidato com o custo e caminho
func buscaProxima(ax, ay, turno int, excl []int, saida []byte) (Chamado, int, []byte, bool) {
	saida = saida[:0]
	inicio := ay*largMapa + ax
	tocados = append(tocados[:0], int32(inicio))
	gCusto[inicio] = 0

	dMax := 30000
	achouPrimeiro := false
	var melhor Chamado
	melhorCel, melhorCusto, melhorValor, melhorDist := -1, 0, 0, 0
	expansoes := 0

	for ini := 0; ini < len(tocados); ini++ {
		c := int(tocados[ini])
		d := int(gCusto[c])
		if d > dMax {
			break
		}
		expansoes++
		if expansoes > maxCelulasBFS {
			break
		}
		x, y := c%largMapa, c/largMapa

		if contaCel[c] > 0 {
			chegada := turno + d - 1
			if d == 0 {
				chegada = turno
			}
			custo := d + distanciaAoHospital(x, y) + 1
			for _, ind := range [2]*indiceEspacial{indice, indiceGrave} {
				raiz := ind.linhas[y]
				k, ok := sucessorOuIgual(raiz, chave(x, 0))
				for ok && xDaChave(k) == x {
					cc, achou := tab.Buscar(idDaChave(k))
					if achou && cc.Prazo >= chegada && !chamadoOcupado(excl, cc.ID) {
						v := cc.Valor
						if ehGrave(cc) {
							v *= pesoGrave
						}
						if melhorCel == -1 || maisRentavel(v, custo, melhorValor, melhorCusto) {
							melhor, melhorCel, melhorCusto, melhorValor, melhorDist = cc, c, custo, v, d
						}
						if !achouPrimeiro {
							achouPrimeiro = true
							dMax = d + folgaBusca(d)
						}
					}
					k, ok = sucessorOuIgual(raiz, k+1)
				}
			}
		}

		for k := 0; k < 4; k++ {
			nx, ny := x+deltaX[k], y+deltaY[k]
			if nx < 0 || ny < 0 || nx >= largMapa || ny >= alturaMapa {
				continue
			}
			nc := ny*largMapa + nx
			if bloqueado[nc] == 1 || gCusto[nc] != -1 {
				continue
			}
			gCusto[nc] = int16(d + 1)
			paiDir[nc] = uint8(k)
			tocados = append(tocados, int32(nc))
		}
	}

	if melhorCel != -1 {
		if cap(saida) < melhorDist {
			saida = make([]byte, melhorDist)
		} else {
			saida = saida[:melhorDist]
		}
		cur := melhorCel
		for i := melhorDist - 1; i >= 0; i-- {
			dd := paiDir[cur]
			saida[i] = dd
			cur -= deltaCelula(dd)
		}
	}
	for _, c := range tocados {
		gCusto[c] = -1
	}
	orcamento -= expansoes
	return melhor, melhorCusto, saida, melhorCel != -1
}
