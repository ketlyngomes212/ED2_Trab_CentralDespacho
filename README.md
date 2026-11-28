# Central de Despacho — etapa 2

Ketlyn Gomes de Oliveira (GRR 20252054) e Luigi Favaro (GRR 20254073)

## Como compilar

    go build -o meubot .

## Estruturas (etapa 2)

- Etapa 1 mantida: AVL por linha (comuns e graves), tabela hash por id, heap de prazos, vetor de alvos atribuídos.
- `mapa.go`: grade de bloqueios (`[]uint8`), BFS multi-fonte a partir dos hospitais no tempo de preparo
  (`distHosp`, `[]int16`) e A* com Manhattan como heurística para o caminho até o chamado.
- `estrategia.go`: cada ambulância guarda o alvo e o caminho; ocupada desce o campo `distHosp` até o hospital.
