package main

import (
	"fmt"
	"math"
	"sync"
)

type Graph struct {
	vertices int
	edges    []Edge
}

type Edge struct {
	source      int
	destination int
	weight      int
}

func newGraph(verticesAmount int) *Graph {
	return &Graph{vertices: verticesAmount, edges: []Edge{}}
}

func (g *Graph) addEdge(source, destination, weight int) {
	g.edges = append(g.edges, Edge{source, destination, weight})
}

func (g *Graph) createMatrix() [][]int {
	const inf = math.MaxInt32
	distanceMatrix := make([][]int, g.vertices)
	for i := 0; i < g.vertices; i++ {
		distanceMatrix[i] = make([]int, g.vertices)
		for j := 0; j < g.vertices; j++ {
			if i == j {
				distanceMatrix[i][j] = 0
			}
			distanceMatrix[i][j] = inf
		}

	}
	for _, edge := range g.edges {
		distanceMatrix[edge.source][edge.destination] = edge.weight
	}
	return distanceMatrix
}

func floydWarshall(distanceMatris [][]int, vertexies int) [][]int {
	const inf = math.MaxInt32
	for k := 0; k < vertexies; k++ { // loop from the lecture
		changesChanel := make(chan [3]int, vertexies*vertexies)
		var wg sync.WaitGroup
		for i := 0; i < vertexies; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				for j := 0; j < vertexies; j++ {
					if distanceMatris[i][k] != inf && distanceMatris[k][j] != inf {
						newDistince := distanceMatris[i][k] + distanceMatris[k][j]
						if newDistince < distanceMatris[i][j] {
							changesChanel <- [3]int{i, j, newDistince} // Send soruce, distination and the new value
						}
					}
				}
			}(i)
		}

		wg.Wait()
		close(changesChanel)

		for change := range changesChanel {
			i, j, newDist := change[0], change[1], change[2]
			distanceMatris[i][j] = newDist
		}
	}

	return distanceMatris
}

func PrintGraph(dm [][]int) {
	const inf = math.MaxInt32

	fmt.Print("Node")
	for col := range dm[0] {
		fmt.Printf("%4d", col)
	}
	fmt.Println("\n")
	for rownum, row := range dm {
		fmt.Printf("%-4d", rownum)
		for _, val := range row {
			if val == inf {
				fmt.Print(" inf")
			} else {
				fmt.Printf("%4d", val)
			}
		}
		fmt.Println()
	}
}

func main() {
	directedGraph := newGraph(4)

	directedGraph.addEdge(0, 2, 10)
	directedGraph.addEdge(0, 3, 3)
	directedGraph.addEdge(3, 1, 5)
	directedGraph.addEdge(1, 3, 2)
	directedGraph.addEdge(1, 2, 8)
	directedGraph.addEdge(2, 0, 2)
	directedGraph.addEdge(2, 1, 8)

	distanceMatris := directedGraph.createMatrix()
	fmt.Println("Shortest Paths After Concurrent Floyd-Warshall:")
	distances := floydWarshall(distanceMatris, directedGraph.vertices)
	PrintGraph(distances)
}
