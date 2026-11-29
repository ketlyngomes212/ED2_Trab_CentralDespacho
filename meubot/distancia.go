//distancia.go implementa a distância de Manhattan entre dois pontos
//no mapa, a qual foi utilizada na Etapa 1.
//Na Etapa 2, foi utilizada apenas como heurística no A*.

package main

func calculaDistancia(x1, y1, x2, y2 int) int {
	dx := x1 - x2
	if dx < 0 {
		dx = -dx
	}

	dy := y1 - y2
	if dy < 0 {
		dy = -dy
	}

	return dx + dy
}
