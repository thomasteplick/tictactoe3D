/*
Tic-Tac-Toe in 3-D, cube storage/access test
*/
package main

import "fmt"

// map plane cells in each axis to the actual cell number
func createCellMaps() {
	const (
		naxes   = 3
		nplanes = 3
		dim     = 3
		ncells  = 27
	)

	// allocate
	tictactoe3d := make([][][]int, dim)
	for i := range tictactoe3d {
		tictactoe3d[i] = make([][]int, dim)
		for j := range tictactoe3d[i] {
			tictactoe3d[i][j] = make([]int, dim)
		}
	}

	// initialize to the actual cell numbers
	for i := range tictactoe3d {
		for j := range tictactoe3d[i] {
			for k := range tictactoe3d[i][j] {
				tictactoe3d[i][j][k] = i*dim*dim + j*dim + k
				fmt.Printf("%d, ", tictactoe3d[i][j][k])
			}
		}
	}
	fmt.Println()
	fmt.Println()

	// allocate
	cellMap := make([][][](int), naxes)
	for i := range cellMap {
		cellMap[i] = make([][](int), nplanes)
		for j := range cellMap[i] {
			cellMap[i][j] = make([](int), ncells/3)
		}
	}

	// set the cell for each axis i, j, k = 0, 1, 2

	// first axis, planes in j-k, normal to i = 0
	for i := range dim {
		fmt.Printf("first axis, plane = %d\n", i)
		for j := range dim {
			for k := range dim {
				cellMap[0][i][j*dim+k] = tictactoe3d[i][j][k]
				fmt.Printf("%d ", cellMap[0][i][j*dim+k])
			}
		}
		fmt.Println()
	}
	fmt.Println()
	// second axis, planes in i-k, normal to j = 1
	for j := range dim {
		fmt.Printf("second axis, plane = %d\n", j)
		for i := range dim {
			for k := range dim {
				cellMap[1][j][i*dim+k] = tictactoe3d[i][j][k]
				fmt.Printf("%d ", cellMap[1][j][i*dim+k])
			}
		}
		fmt.Println()
	}
	fmt.Println()

	// third axis, planes in i-j, normal to k
	for k := range dim {
		fmt.Printf("third axis, plane = %d\n", k)
		for i := range dim {
			for j := range dim {
				cellMap[2][k][i*dim+j] = tictactoe3d[i][j][k]
				fmt.Printf("%d ", cellMap[2][k][i*dim+j])
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func main() {
 createCellMaps()
}
