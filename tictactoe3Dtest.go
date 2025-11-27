/*
Tic-Tac-Toe in 3-D, cube storage/access test
*/
package main

import "fmt"

const (
	dim = 3
)

type TicTacToe3D struct {
	tensorMoves [][][]int
	vecMoves    [](*int)
}

func newTicTacToe3D() *TicTacToe3D {
	// allocate
	cube := make([][][]int, dim)
	vecMoves := make([](*int), dim*dim*dim)
	for i := range cube {
		cube[i] = make([][]int, dim)
		for j := range cube[i] {
			cube[i][j] = make([]int, dim)
		}
	}
	ttt3D := TicTacToe3D{tensorMoves: cube, vecMoves: vecMoves}
	return &ttt3D
}

// initialize
func (ttt *TicTacToe3D) initTicTacToe3D() {
	for i := range ttt.tensorMoves {
		for j := range ttt.tensorMoves[i] {
			for k := range ttt.tensorMoves[i][j] {
				ttt.tensorMoves[i][j][k] = i*dim*dim + j*dim + k
				ttt.vecMoves[i*dim*dim+j*dim+k] = &ttt.tensorMoves[i][j][k]
				fmt.Printf("%d, ", ttt.tensorMoves[i][j][k])
			}
		}
	}
	fmt.Println()
}

// test
func (ttt *TicTacToe3D) testTicTacToe3D() {
	// first dimension, planes in i-j, normal to k
	fmt.Println("k dimension in tensorMoves[i][j][k]")
	for i := range dim {
		for j := range dim {
			for k := range dim {
				fmt.Printf("%d, ", ttt.tensorMoves[i][j][k])
			}
			fmt.Println()
			for k := range dim {
				fmt.Printf("%d, ", *ttt.vecMoves[i*dim*dim+j*dim+k])
			}
			fmt.Println()
		}
	}

	// second dimension, planes in j-k, normal to i
	fmt.Println("j dimension in tensorMoves[i][j][k]")
	for i := range dim {
		for k := range dim {
			for j := range dim {
				fmt.Printf("%d, ", ttt.tensorMoves[i][j][k])
			}
			fmt.Println()
			for j := range dim {
				fmt.Printf("%d, ", *ttt.vecMoves[i*dim*dim+j*dim+k])
			}
			fmt.Println()
		}
	}

	// third dimension, planes in i-k, normal to j
	fmt.Println("i dimension in tensorMoves[i][j][k]")
	for j := range dim {
		for k := range dim {
			for i := range dim {
				fmt.Printf("%d, ", ttt.tensorMoves[i][j][k])
			}
			fmt.Println()
			for i := range dim {
				fmt.Printf("%d, ", *ttt.vecMoves[i*dim*dim+j*dim+k])
			}
			fmt.Println()
		}
	}
}

func main() {
	// create new TicTacToe3D
	ttt := newTicTacToe3D()

	// Initialize
	ttt.initTicTacToe3D()

	// test
	ttt.testTicTacToe3D()
}
