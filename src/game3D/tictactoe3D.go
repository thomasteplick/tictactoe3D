/*
Play the game Tic-Tac-Toe in 3D.  User submits moves using numbered cells in a grid.
There are three planes of 9 cells in each plane.  Each plane is the standard Tic-Tac-Toe
game board.  The user makes the first move by selecting a plane and then a number from
the respective select list.  The machine makes a move in response.  The goal is to have three x or o in
a row, column, or diagonal.  The X or O are displayed with blue or red background
colors signifying the user and the machine, respectively.  Upon creating three-in-a-row, a line
is drawn through the cells having the sequence.  The machine strategy for choosing
a move is the following priority:
	1.  If a row, column, or diagonal has two Os and a space, move to the space
	2.  If a row, column, or diagonal has two Xs and a space, move to the space
	3.  if a row, column, or diagonal has one O and two spaces, move to one of the spaces
	4.  Move to center of cube (13) if unoccupied
	5.  Move to center cell = 5 if unoccupied
	6.  Move to a corner cell if unoccupied
	7.  Move to a side cell
	8.  No moves available
Once a position is chosen it cannot be changed; it is disabled in the select list.
The machine cannot lose; it can only win or tie.
*/

package main

import (
	"bufio"
	"context"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	addr             = "127.0.0.1:8080"             // http server listen address
	fileTicTacToe3D  = "templates/tictactoe3D.html" // html for tic-tac-toe
	patternTicTacToe = "/tictactoe3D"               // http handler for playing TicTacToe3D
	xlabels          = 11                           // # labels on x axis
	ylabels          = 3                            // # labels on y axis
	movepositions    = "movepositions.csv"          // move positions:  list of (position,player)
	dataDir          = "data/"                      // directory for player positions
	rows             = 300                          // rows in canvas
	cols             = 300                          // columns in canvas
	planeDim         = 3                            // dimension of a plane wrt cells, 3x3
	planeDim2        = 9                            // number of cells in each plane
	ncells           = 27                           // total number of cells
	maxMoves         = 27                           // game consists of a max of 3planes * 9cells/plane moves
	segLen           = 10                           // 7-segment number length
	planeSize        = 100                          // plane size in the y direction.
	cellSize         = planeSize / planeDim         // cell dimensions in x and y
	nsegments        = 7                            // number of segments in 7-segment number
	movePriorities   = 8                            // number of machine move priorities
)

// Type to contain all the HTML template actions
type PlotT struct {
	Grid       []string // plotting grid
	Status     string   // status of the plot
	GameResult string   // win, lose, draw
	Xlabel     []string // x-axis labels
	Ylabel     []string // y-axis labels
	Disable1   string   // disable grid Position 1 in select element
	Disable2   string
	Disable3   string
	Disable4   string
	Disable5   string
	Disable6   string
	Disable7   string
	Disable8   string
	Disable9   string
	Disable11  string
	Disable12  string
	Disable13  string
	Disable14  string
	Disable15  string
	Disable16  string
	Disable17  string
	Disable18  string
	Disable19  string
	Disable21  string
	Disable22  string
	Disable23  string
	Disable24  string
	Disable25  string
	Disable26  string
	Disable27  string
	Disable28  string
	Disable29  string
}

// Type to hold the minimum and maximum data values of the MSE in the Learning Curve
type Endpoints struct {
	xmin int
	xmax int
	ymin int
	ymax int
}

// TicTacToe3D position data for the 3x3 cells in a plane
// independent of axis
type Position struct {
	num      int   // position number:  1, 2, ..., 27
	segments []int // 7-segment number
	xmid     int   // middle cell location in x dir
	ymid     int   // middle cell location in y dir
}

// position in plot for the 7-segment  number
type Segment struct {
	xstart, xend int
	ystart, yend int
}

// group of 3 cells in a row, col, diag that are X or O
type Cell3Stat struct {
	cells  [3]int // cells that win or lose
	status string // win, lose, draw, continue
}

// Data structure for holding the game TicTacToe3D state
type TicTacToe3D struct {
	plot      *PlotT     // data to be distributed in the HTML template
	Endpoints            // embedded struct
	vecMoves  []string   // player moves: user, machine, none
	positions []Position // cell positions
	segments  []Segment  // number segments
	Cell3Stat            // embedded struct, win or lose cells
}

// move channel
type MoveCell struct {
	position int
	priority int
}

// location of the cell in the axis and plane
type Location struct {
	plane int
	cell  int
}

// global variables for parse and execution of the html template
// global variable for assigning cells to an index in [0,8]
// global variable for assigning cell
var (
	tmplTicTacToe3D *template.Template
	cellMap         [][][]int
	cellMapReverse  [][]Location
	dimPlaneMoves   [][][]string
)

// init parses the html template files
func init() {
	tmplTicTacToe3D = template.Must(template.ParseFiles(fileTicTacToe3D))
}

// newTicTacToe3D constructs an instance
func newTicTacToe3D(plot *PlotT, axis int) (*TicTacToe3D, error) {
	// Read the training parameters in the HTML Form

	ttt3d := TicTacToe3D{
		positions: make([]Position, maxMoves),
		segments:  make([]Segment, nsegments),
		vecMoves:  make([]string, maxMoves),
		plot:      plot,
	}
	ttt3d.Endpoints = Endpoints{
		xmin: 0,
		xmax: cols - 1,
		ymin: 0,
		ymax: rows - 1,
	}

	/*  7-segment number, clockwise numbering
	 __     0
	|  |  5   1
	 __     6
	|  |  4   2
	 __     3

	*/

	const (
		segLen12 = segLen / 2
		segLen32 = 3 * segLen / 2
	)

	// define the 7-segments, 0-6
	ttt3d.segments[0] = Segment{
		xstart: 0,
		xend:   segLen,
		ystart: segLen,
		yend:   segLen}
	ttt3d.segments[1] = Segment{
		xstart: segLen12,
		xend:   segLen,
		ystart: 0,
		yend:   segLen}
	ttt3d.segments[2] = Segment{
		xstart: 0,
		xend:   segLen12,
		ystart: -segLen,
		yend:   0}
	ttt3d.segments[3] = Segment{
		xstart: -segLen,
		xend:   0,
		ystart: -segLen,
		yend:   -segLen}
	ttt3d.segments[4] = Segment{
		xstart: -segLen,
		xend:   -segLen12,
		ystart: -segLen,
		yend:   0}
	ttt3d.segments[5] = Segment{
		xstart: -segLen12,
		xend:   0,
		ystart: 0,
		yend:   segLen}
	ttt3d.segments[6] = Segment{
		xstart: -segLen12,
		xend:   segLen12,
		ystart: 0,
		yend:   0}

	/* cell positions in a plane
	   	1 2 3
	    4 5 6
	    7 8 9
	*/
	/* planes
	3
	2
	1
	*/

	segments := [9][]int{
		{1, 2},
		{0, 1, 3, 4, 6},
		{0, 1, 2, 3, 6},
		{1, 2, 5, 6},
		{0, 2, 3, 5, 6},
		{0, 2, 3, 4, 5, 6},
		{0, 1, 2},
		{0, 1, 2, 3, 4, 5, 6},
		{0, 1, 2, 3, 5, 6},
	}

	// define cell positions 1-9 middle, accounting for x skew
	for n := range ncells {
		// map cell 0-26 to a plane 0,1,2
		// map cell 0-26 to 0-8 in a plane
		// map cell 0-26 to row,col (0,1,2) in a plane
		//plane := n / planeDim2
		//cell := n % planeDim2

		plane := cellMapReverse[axis][n].plane
		cell := cellMapReverse[axis][n].cell
		row := cell / planeDim
		col := cell % planeDim

		// define bottom left corner of a cell as a reference
		// x-axis is left to right, y-axis is bottom to top
		// x-axis accounts for skew of 45 deg
		del := (planeDim-row-1)*cellSize + cellSize/2
		y := plane*planeSize + del
		x := 2*col*cellSize + del + cellSize
		ttt3d.positions[n] = Position{
			num:      n + 1,
			segments: segments[cell],
			xmid:     x,
			ymid:     y,
		}
	}
	return &ttt3d, nil
}

// draw an X in cell i, i = 0, 1, ..., 8 if user player
func (ttt3d *TicTacToe3D) drawX(pos int) {
	// maximun lengths of the lines in X
	npts := int(math.Sqrt(10.0*10.0 + 20.0*20.0))
	var (
		delx, dely float64
	)
	// x is skewed
	xstart := [2]float64{-10.0, 0}
	xstop := [2]float64{10.0, 0}
	ystart := [2]float64{-5.0, -5.0}
	ystop := [2]float64{5.0, 5.0}

	for i := range xstart {
		delx = float64(xstop[i]-xstart[i]) / float64(npts)
		dely = float64(ystop[i]-ystart[i]) / float64(npts)
		x := xstart[i] + float64(ttt3d.positions[pos].xmid)
		y := ystart[i] + float64(ttt3d.positions[pos].ymid)
		for range npts {
			row := int(float64(ttt3d.ymax) - y + 0.5)
			col := int(x - float64(ttt3d.xmin) + 0.5)
			ttt3d.plot.Grid[row*cols+col] = "online"
			x += delx
			y += dely
		}
	}
}

// draw a O in cell i, i = 0, 1, ..., 8 if machine player
func (ttt3d *TicTacToe3D) drawO(pos int) {
	xcenter := ttt3d.positions[pos].xmid
	ycenter := ttt3d.positions[pos].ymid
	// since segLen = 10, make the radius .5*SegLen
	rad := 5.0
	npts := int(2.0*math.Pi*rad + 0.5)
	delta := 1.0 / rad
	ang := 0.0
	// skew the x coordinate
	for range npts {
		y := math.Sin(ang)
		x := float64(xcenter) + rad*(math.Cos(ang)+.5*(1.0+y))
		y = float64(ycenter) + rad*y
		row := int(float64(ttt3d.ymax) - y + .5)
		col := int(x - float64(ttt3d.xmin) + .5)
		ttt3d.plot.Grid[row*cols+col] = "online"
		ang += delta
	}
}

// draw the cell number at cell i and Position pos if player is none
func (ttt3d *TicTacToe3D) drawNumber(i int, pos *Position) {
	// plot the segments for this number
	npts := int(math.Sqrt(2*segLen*segLen) + .5)
	var (
		x, y, delx, dely float64
	)

	// loop over the segments
	for _, seg := range pos.segments {
		y = float64(ttt3d.positions[i].ymid + ttt3d.segments[seg].ystart)
		x = float64(ttt3d.positions[i].xmid + ttt3d.segments[seg].xstart)
		delx = float64(ttt3d.segments[seg].xend-ttt3d.segments[seg].xstart) / float64(npts)
		dely = float64(ttt3d.segments[seg].yend-ttt3d.segments[seg].ystart) / float64(npts)

		// draw this segment
		for range npts {
			row := int(float64(ttt3d.ymax) - y + .5)
			col := int(x - float64(ttt3d.xmin) + .5)
			ttt3d.plot.Grid[row*cols+col] = "online"
			y += dely
			x += delx
		}
	}
}

// insert background colors blue for user, red for machine, white for none
func (ttt3d *TicTacToe3D) drawColor(axis int) {
	var (
		xStart int
		yStart int
	)

	// loop over cells 0-26
	for n := range ncells {
		// 3 planes in [0,1,2], each has 9 cells in [0,...,8]
		//plane := cell / planeDim2
		//baseCell := cell % planeDim2
		plane := cellMapReverse[axis][n].plane
		cell := cellMapReverse[axis][n].cell
		row := cell / planeDim
		col := cell % planeDim
		yStart = plane*planeSize + (planeDim-row-1)*cellSize
		xStart = 2*col*cellSize + (planeDim-row-1)*cellSize

		// loop over this cell and incorporate x dimension skew
		for y := yStart; y < yStart+cellSize; y++ {
			for x := xStart; x < xStart+2*cellSize; x++ {
				row := ttt3d.ymax - y
				col := x - ttt3d.xmin
				ttt3d.plot.Grid[row*cols+col] = ttt3d.vecMoves[n]
			}
			// skew in x
			xStart++
		}
	}
}

func (ttt3d *TicTacToe3D) drawCrossedLines() {
	// draw crossed horizontal and skewed vertical lines
	// in all three planes

	const nplanes = 3

	xstart1 := planeSize / 3
	xstop1 := xstart1 + 2*planeSize
	ystart1 := planeSize / 3
	ystart2 := 2 * ystart1

	// loop over the planes
	for plane := range nplanes {
		// 2 horizonal lines
		y1 := plane*planeSize + ystart1
		y2 := plane*planeSize + ystart2
		for x := xstart1; x < xstop1; x++ {
			row := ttt3d.ymax - y1
			col := x - ttt3d.xmin
			ttt3d.plot.Grid[row*cols+col] = "online"
			ttt3d.plot.Grid[(row+1)*cols+col] = "online"
			row = ttt3d.ymax - y2
			col = x + xstart1 - ttt3d.xmin
			ttt3d.plot.Grid[row*cols+col] = "online"
			ttt3d.plot.Grid[(row+1)*cols+col] = "online"
		}

		// 2 vertical lines
		y1 = plane * planeSize
		for y := 0; y < planeSize; y++ {
			row := ttt3d.ymax - y1 - y
			col := 2*ystart1 + y - ttt3d.xmin
			ttt3d.plot.Grid[row*cols+col] = "online"
			ttt3d.plot.Grid[row*cols+col+1] = "online"
			col = 2*ystart2 + y - ttt3d.xmin
			ttt3d.plot.Grid[row*cols+col] = "online"
			ttt3d.plot.Grid[row*cols+col+1] = "online"
		}
	}

}

// Draw a line through the three cells in a row, column, or diagonal
// when status is win or lose
func (ttt3d *TicTacToe3D) drawCell3Stat() {
	// Assuming cells are placed in slice in consecutive order
	// such that the first cell can reach the third cell by going through
	// the second cell.  Interpolate points between the cells and place in
	// plot.Grid
	switch ttt3d.status {
	case "win":
		// draw a line through the winning/losing cells
		for i := range len(ttt3d.cells) - 1 {
			first := ttt3d.cells[i]
			second := ttt3d.cells[i+1]
			x1 := float64(ttt3d.positions[first].xmid)
			y1 := float64(ttt3d.positions[first].ymid)
			x2 := float64(ttt3d.positions[second].xmid)
			y2 := float64(ttt3d.positions[second].ymid)
			// interpolate this number of points proportional to Euclidean distance
			npts := int(math.Sqrt(float64((x1-x2)*(x1-x2) + (y1-y2)*(y1-y2))))
			delx := float64((x2 - x1)) / float64(npts)
			dely := float64((y2 - y1)) / float64(npts)
			// loop to draw the points
			interpX := x1
			interpY := y1
			for range npts {
				row := int((float64(ttt3d.ymax) - interpY) + .5)
				col := int((interpX - float64(ttt3d.xmin)) + .5)
				ttt3d.plot.Grid[row*cols+col] = "winloseline"
				interpX += delx
				interpY += dely
			}
		}
	case "lose":
		// draw a line through the winning/losing cells
		for i := range len(ttt3d.cells) - 1 {
			first := ttt3d.cells[i]
			second := ttt3d.cells[i+1]
			x1 := float64(ttt3d.positions[first].xmid)
			y1 := float64(ttt3d.positions[first].ymid)
			x2 := float64(ttt3d.positions[second].xmid)
			y2 := float64(ttt3d.positions[second].ymid)
			// interpolate this number of points proportional to Euclidean distance
			npts := int(math.Sqrt(float64((x1-x2)*(x1-x2) + (y1-y2)*(y1-y2))))
			delx := float64((x2 - x1)) / float64(npts)
			dely := float64((y2 - y1)) / float64(npts)
			// loop to draw the points
			interpX := x1
			interpY := y1
			for range npts {
				row := int((float64(ttt3d.ymax) - interpY) + .5)
				col := int((interpX - float64(ttt3d.xmin)) + .5)
				ttt3d.plot.Grid[row*cols+col] = "winloseline"
				interpX += delx
				interpY += dely
			}
		}
	case "draw":
		fmt.Println("draw status called in drawCell3Stat, not used")
	case "continue":
		fmt.Println("continue status called in drawCell3Stat, not used")
	}
}

// gridFill inserts player moves using red and blue cell background color,
// draws Xs and Os for user and machine, draws line through cells for win/lose
func (ttt3d *TicTacToe3D) gridFill(status string, axis int) error {

	// Mark the data x-y coordinate online at the corresponding
	// grid row/column.

	ttt3d.plot.Grid = make([]string, rows*cols)
	ttt3d.plot.Xlabel = make([]string, xlabels)
	ttt3d.plot.Ylabel = make([]string, ylabels)

	// first insert background colors blue for user, red for machine, white for none
	ttt3d.drawColor(axis)

	// draw crossed horizontal and vertical lines
	// write over any background colors that get in the way
	ttt3d.drawCrossedLines()

	// third, insert numbers 1-9 in the grid cells that are none
	// insert X or O in cells that are user or machine
	// loop over all the cell positions
	for i, pos := range ttt3d.positions {
		switch ttt3d.vecMoves[i] {
		case "none":
			ttt3d.drawNumber(i, &pos)
		case "user":
			ttt3d.drawX(i)
		case "machine":
			ttt3d.drawO(i)
		}
	}

	// fourth, if win or lose, draw a line through the winning cells
	// insert a line that crosses the cells that comprise 3-in-a-row (a win or lose status)
	if status == "win" || status == "lose" {
		ttt3d.drawCell3Stat()
	}
	return nil
}

// get the status of this plane for a goroutine processing this axis
func planeStatus(ctx context.Context, chanStatus chan<- Cell3Stat, vecMoves []string, axis int, plane int) {
	status := "continue"
	// convert vector to matrix for ease of analysis
	matMoves := make([][]string, planeDim)
	for i := range matMoves {
		matMoves[i] = make([]string, planeDim)
	}
	for i := range matMoves {
		for j := range matMoves[i] {
			matMoves[i][j] = vecMoves[i*planeDim+j]
		}
	}

	// check rows for three matches
	for i := range matMoves {
		if matMoves[i][0] != "none" &&
			matMoves[i][0] == matMoves[i][1] &&
			matMoves[i][0] == matMoves[i][2] &&
			matMoves[i][1] == matMoves[i][2] {
			status = "win"
			if matMoves[i][0] == "machine" {
				status = "lose"
			}
			select {
			case chanStatus <- Cell3Stat{
				cells: [3]int{cellMap[axis][plane][i*planeDim+0],
					cellMap[axis][plane][i*planeDim+1],
					cellMap[axis][plane][i*planeDim+2]},
				status: status}:
				return
			case <-ctx.Done():
				return
			}
		}
	}

	// check columns for three matches
	for j := range planeDim {
		if matMoves[0][j] != "none" &&
			matMoves[0][j] == matMoves[1][j] &&
			matMoves[0][j] == matMoves[2][j] &&
			matMoves[1][j] == matMoves[2][j] {
			status = "win"
			if matMoves[0][j] == "machine" {
				status = "lose"
			}
			select {
			case chanStatus <- Cell3Stat{
				cells: [3]int{cellMap[axis][plane][0*planeDim+j],
					cellMap[axis][plane][1*planeDim+j],
					cellMap[axis][plane][2*planeDim+j]},
				status: status}:
				return
			case <-ctx.Done():
				return
			}
		}
	}
	// check diagonals for three matches
	// upper left to lower right, main diagonal
	if matMoves[0][0] != "none" &&
		matMoves[0][0] == matMoves[1][1] &&
		matMoves[0][0] == matMoves[2][2] {
		status = "win"
		if matMoves[0][0] == "machine" {
			status = "lose"
		}
		select {
		case chanStatus <- Cell3Stat{
			cells: [3]int{cellMap[axis][plane][0*planeDim+0],
				cellMap[axis][plane][1*planeDim+1],
				cellMap[axis][plane][2*planeDim+2]},
			status: status}:
			return
		case <-ctx.Done():
			return
		}
	}
	// upper right to lower left, cross diagonal
	if matMoves[0][2] != "none" &&
		matMoves[0][2] == matMoves[1][1] &&
		matMoves[0][2] == matMoves[2][0] {
		status = "win"
		if matMoves[0][2] == "machine" {
			status = "lose"
		}
		select {
		case chanStatus <- Cell3Stat{
			cells: [3]int{cellMap[axis][plane][0*planeDim+2],
				cellMap[axis][plane][1*planeDim+1],
				cellMap[axis][plane][2*planeDim+0]},
			status: status}:
			return
		case <-ctx.Done():
			return
		}
	}

	// check if no spaces left, means a draw (tie)
	spaces := 0
	for i := range matMoves {
		for j := range matMoves[i] {
			if matMoves[i][j] == "none" {
				spaces++
			}
		}
	}
	if spaces == 0 {
		status = "draw"
		select {
		case chanStatus <- Cell3Stat{
			cells:  [3]int{},
			status: status}:
			return
		case <-ctx.Done():
			return
		}
	}
	select {
	case chanStatus <- Cell3Stat{
		cells:  [3]int{},
		status: status}:
		return
	case <-ctx.Done():
		return
	}
}

// control dimension status collection, launch goroutines for each plane in the dimension
func (ttt3d *TicTacToe3D) dimensionStatus(ctxgame context.Context, axis int, gameStatus chan<- Cell3Stat) {
	// create goroutines for each plane in this axis, the axes are orthogonal
	// send the vecMoves for the plane and the cell mapping
	// send the cancel context and dimension status channel

	dimStatus := make(chan Cell3Stat)
	ctxdim, cancel := context.WithCancel(context.Background())
	defer cancel()
	cell3stat := Cell3Stat{}
	status := "continue"
	// copy the moves from vecMoves to this dimension and all planes
	for j := range planeDim {
		for k := range dimPlaneMoves[axis][j] {
			dimPlaneMoves[axis][j][k] = ttt3d.vecMoves[cellMap[axis][j][k]]
		}
		go planeStatus(ctxdim, dimStatus, dimPlaneMoves[axis][j], axis, j)
	}

	drawCount := 0
	// collect the status, check for win/lose, send cells and cancel
	for range planeDim {
		select {
		case cell3stat = <-dimStatus:
			status = cell3stat.status
			//  check for win,lose
			// save status and cells
			if status == "win" || status == "lose" {
				// send back cells in win/lose
				ttt3d.cells = cell3stat.cells
				cancel()
				select {
				case gameStatus <- cell3stat:
					return
				case <-ctxgame.Done():
					return
				}
			}

			//  save status of continue or draw
			if status == "draw" {
				drawCount++
				// need all axes planes to return draw
				if drawCount != planeDim {
					status = "continue"
				}
			}
		case <-ctxgame.Done():
			return
		}
	}
	select {
	case gameStatus <- Cell3Stat{
		cells:  [3]int{},
		status: status}:
	case <-ctxgame.Done():
	}
}

// non-axis planes that can have three-in-a-row
func (ttt3d *TicTacToe3D) nonAxisPlaneStatus(ctxgame context.Context, gameStatus chan<- Cell3Stat) {
	status := "continue"

	// check diagonals for three matches, user or machine
	// all include the center cell 13
	if ttt3d.vecMoves[13] == "none" {
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// diagonal to diagonal corners
	// 1
	if ttt3d.vecMoves[0] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[0] == ttt3d.vecMoves[26] {
		status = "win"
		if ttt3d.vecMoves[0] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{0, 13, 26},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// 2
	if ttt3d.vecMoves[2] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[2] == ttt3d.vecMoves[24] {
		status = "win"
		if ttt3d.vecMoves[2] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{2, 13, 24},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// 3
	if ttt3d.vecMoves[6] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[6] == ttt3d.vecMoves[20] {
		status = "win"
		if ttt3d.vecMoves[6] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{6, 13, 20},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// 4
	if ttt3d.vecMoves[8] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[8] == ttt3d.vecMoves[18] {
		status = "win"
		if ttt3d.vecMoves[8] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{8, 13, 18},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// side to diagonal side
	// 5
	if ttt3d.vecMoves[1] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[1] == ttt3d.vecMoves[25] {
		status = "win"
		if ttt3d.vecMoves[1] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{1, 13, 25},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// 6
	if ttt3d.vecMoves[5] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[5] == ttt3d.vecMoves[21] {
		status = "win"
		if ttt3d.vecMoves[5] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{5, 13, 21},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// 7
	if ttt3d.vecMoves[7] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[7] == ttt3d.vecMoves[19] {
		status = "win"
		if ttt3d.vecMoves[7] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{7, 13, 19},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// 8
	if ttt3d.vecMoves[3] == ttt3d.vecMoves[13] &&
		ttt3d.vecMoves[3] == ttt3d.vecMoves[23] {
		status = "win"
		if ttt3d.vecMoves[3] == "machine" {
			status = "lose"
		}
		select {
		case gameStatus <- Cell3Stat{
			cells:  [3]int{3, 13, 23},
			status: status}:
			return
		case <-ctxgame.Done():
			return
		}
	}

	// don't check for draw because other dimension planes do so
	// and checking here will be redundant
	select {
	case gameStatus <- Cell3Stat{
		cells:  [3]int{},
		status: status}:
		return
	case <-ctxgame.Done():
		return
	}
}

// check game status:  win, lose, draw, continue
func (ttt3d *TicTacToe3D) gameStatus() string {

	status := "continue"
	// create gameStatus channel and cancel context
	gameStatus := make(chan Cell3Stat)
	ctxgame, cancel := context.WithCancel(context.Background())
	defer cancel()
	cell3stat := Cell3Stat{}

	// loop over the three dimensions/axes
	for i := range planeDim {
		// run status on each axes's planes, each axis has 3 planes
		go ttt3d.dimensionStatus(ctxgame, i, gameStatus)
	}

	// run status on non-axis planes from diagonal corners and diagonal edges
	go ttt3d.nonAxisPlaneStatus(ctxgame, gameStatus)

	drawCount := 0
	// loop to collect status from axes planes and non-Axis planes
	for range planeDim + 1 {
		cell3stat = <-gameStatus
		status = cell3stat.status
		ttt3d.status = status
		//  check for win,lose
		// save status and cells
		if status == "win" || status == "lose" {
			// save cells if win/lose, then return
			cancel()
			ttt3d.cells = cell3stat.cells
			break
		}

		//  save status of continue or draw
		if status == "draw" {
			drawCount++
			// need all axes planes to return draw
			if drawCount != planeDim {
				ttt3d.status = "continue"
				status = "continue"
			}
		}
	}
	return status
}

// machineMovePlane() takes a plane and selects the next move for the machine
func machineMovePlane(dimMove chan<- MoveCell, vecMoves []string, axis int, plane int) {
	corners := [4]int{0, 2, 6, 8}
	sides := [4]int{1, 3, 5, 7}

	// parameters used in first three priorities
	type MachineMoveParams struct {
		player      string
		playerCount int
		spaceCount  int
	}

	// priority order: 1, 2, 3
	params := [3]MachineMoveParams{
		{player: "machine", playerCount: 2, spaceCount: 1},
		{player: "user", playerCount: 2, spaceCount: 1},
		{player: "machine", playerCount: 1, spaceCount: 2},
	}

	// convert vector to matrix for ease of analysis
	matMoves := make([][]string, planeDim)
	for i := range matMoves {
		matMoves[i] = make([]string, planeDim)
	}
	for i := range matMoves {
		for j := range matMoves[i] {
			matMoves[i][j] = vecMoves[i*planeDim+j]
		}
	}
	// 3 players: user, machine, none
	playerCount := make(map[string]int, 3)
	playerCount["user"] = 0
	playerCount["machine"] = 0
	playerCount["none"] = 0

	var nextMove int
	for i, p := range params {
		// priority 1 move, machine wins with this move
		// priority 2 move, prevent user from winning on it's next move
		// priority 3 move, force user to prevent machine from winning on next move
		// rows
		for j := range matMoves {
			for k := range matMoves[i] {
				playerCount[matMoves[j][k]]++
				if matMoves[j][k] == "none" {
					nextMove = j*planeDim + k
				}
			}
			if playerCount[p.player] == p.playerCount && playerCount["none"] == p.spaceCount {
				dimMove <- MoveCell{position: cellMap[axis][plane][nextMove], priority: i}
				return
			}
			playerCount["user"] = 0
			playerCount["machine"] = 0
			playerCount["none"] = 0
		}
		// columns
		for k := range planeDim {
			for j := range planeDim {
				playerCount[matMoves[j][k]]++
				if matMoves[j][k] == "none" {
					nextMove = j*planeDim + k
				}
			}
			if playerCount[p.player] == p.playerCount && playerCount["none"] == p.spaceCount {
				dimMove <- MoveCell{position: cellMap[axis][plane][nextMove], priority: i}
				return
			}
			playerCount["user"] = 0
			playerCount["machine"] = 0
			playerCount["none"] = 0
		}
		// main diagonal
		for i := range planeDim {
			playerCount[matMoves[i][i]]++
			if matMoves[i][i] == "none" {
				nextMove = i*planeDim + i
			}
		}
		if playerCount[p.player] == p.playerCount && playerCount["none"] == p.spaceCount {
			dimMove <- MoveCell{position: cellMap[axis][plane][nextMove], priority: i}
			return
		}
		playerCount["user"] = 0
		playerCount["machine"] = 0
		playerCount["none"] = 0

		// cross diagonal
		for i := range planeDim {
			playerCount[matMoves[i][2-i]]++
			if matMoves[i][2-i] == "none" {
				nextMove = i*planeDim + 2 - i
			}
		}
		if playerCount[p.player] == p.playerCount && playerCount["none"] == p.spaceCount {
			dimMove <- MoveCell{position: cellMap[axis][plane][nextMove], priority: i}
			return
		}
		playerCount["user"] = 0
		playerCount["machine"] = 0
		playerCount["none"] = 0
	}

	// center of the 3-D Tic-Tac-Toe, cell 13, is priority 4, in machineMoveNonAxisPlane

	// priority 5 move, center cell is "none"
	if vecMoves[4] == "none" {
		dimMove <- MoveCell{position: cellMap[axis][plane][4], priority: 4}
		return
	}

	// priority 6 move, corners
	for _, val := range corners {
		if vecMoves[val] == "none" {
			dimMove <- MoveCell{position: cellMap[axis][plane][val], priority: 5}
			return
		}
	}

	// priority 7 move, sides
	for _, val := range sides {
		if vecMoves[val] == "none" {
			dimMove <- MoveCell{position: cellMap[axis][plane][val], priority: 6}
			return
		}
	}

	// priority 8, this plane has no available move entries
	dimMove <- MoveCell{position: -1, priority: 7}
}

// machineMoveDimension() finds the next move for the machine for a dimension/axis
func (ttt3d *TicTacToe3D) machineMoveDimension(axis int, gameMove chan<- MoveCell) {
	// create goroutines for each plane in this axis, the axes are orthogonal
	// send the vecMoves for the plane and the cell mapping
	// send the dimension move channel
	// return the highest priority move in gameMove channel

	dimMove := make(chan MoveCell)
	moveCell := MoveCell{}
	var cellMoves [movePriorities]int
	for i := range cellMoves {
		// assign to invalid cell
		cellMoves[i] = -1
	}
	// copy the moves from vecMoves to this dimension and all planes
	for j := range planeDim {
		for k := range dimPlaneMoves[axis][j] {
			dimPlaneMoves[axis][j][k] = ttt3d.vecMoves[cellMap[axis][j][k]]
		}
		go machineMovePlane(dimMove, dimPlaneMoves[axis][j], axis, j)
	}

	// collect the plane moves, prioritize
	for range planeDim {
		moveCell = <-dimMove
		cellMoves[moveCell.priority] = moveCell.position
	}

	// find the highest priority move and send to machineMove
	for i := range cellMoves {
		if cellMoves[i] >= 0 {
			gameMove <- MoveCell{position: cellMoves[i], priority: i}
			break
		}
	}
}

// machineMoveNonAxisPlane() finds the next move for the machine on non-axis planes
// all go through center cell 13
func (ttt3d *TicTacToe3D) machineMoveNonAxisPlane(gameMove chan<- MoveCell) {
	// list of corners
	// list of edge centers
	// loop over moves by priority and check corners and edge centers
	corners := [4][3]int{{0, 13, 26}, {2, 13, 24}, {6, 13, 20}, {8, 13, 18}}
	sides := [4][3]int{{1, 13, 25}, {3, 13, 23}, {5, 13, 21}, {7, 13, 19}}

	// parameters used in first three priorities
	type MachineMoveParams struct {
		player      string
		playerCount int
		spaceCount  int
	}

	// priority order: 1, 2, 3
	params := [3]MachineMoveParams{
		{player: "machine", playerCount: 2, spaceCount: 1},
		{player: "user", playerCount: 2, spaceCount: 1},
		{player: "machine", playerCount: 1, spaceCount: 2},
	}

	// 3 players: user, machine, none
	playerCount := make(map[string]int, 3)
	playerCount["user"] = 0
	playerCount["machine"] = 0
	playerCount["none"] = 0

	var nextMove int
	for i, p := range params {
		// priority 1 move, machine wins with this move
		// priority 2 move, prevent user from winning on its next move
		// priority 3 move, force user to prevent machine from winning on next move
		// corners
		for _, line := range corners {
			for j := range line {
				playerCount[ttt3d.vecMoves[line[j]]]++
				if ttt3d.vecMoves[line[j]] == "none" {
					nextMove = line[j]
				}
			}
			if playerCount[p.player] == p.playerCount && playerCount["none"] == p.spaceCount {
				gameMove <- MoveCell{position: nextMove, priority: i}
				return
			}

			playerCount["user"] = 0
			playerCount["machine"] = 0
			playerCount["none"] = 0
		}
		// sides
		for _, line := range sides {
			for j := range line {
				playerCount[ttt3d.vecMoves[line[j]]]++
				if ttt3d.vecMoves[line[j]] == "none" {
					nextMove = line[j]
				}
			}
			if playerCount[p.player] == p.playerCount && playerCount["none"] == p.spaceCount {
				gameMove <- MoveCell{position: nextMove, priority: i}
				return
			}

			playerCount["user"] = 0
			playerCount["machine"] = 0
			playerCount["none"] = 0
		}
	}
	// center of the 3-D Tic-Tac-Toe, cell 13, is priority 4, in machineMoveNonAxisPlane
	if ttt3d.vecMoves[13] == "none" {
		gameMove <- MoveCell{position: 13, priority: 3}
		return
	}

	// priority 6 move, corners
	for _, line := range corners {
		for j := range line {
			if ttt3d.vecMoves[line[j]] == "none" {
				gameMove <- MoveCell{position: line[j], priority: 5}
				return
			}
		}
	}

	// priority 7 move, sides
	for _, line := range sides {
		for j := range line {
			if ttt3d.vecMoves[line[j]] == "none" {
				gameMove <- MoveCell{position: line[j], priority: 6}
				return
			}
		}
	}

	// priority 8, this plane has no available move entries
	gameMove <- MoveCell{position: -1, priority: 7}

}

// machine move based on priority
func (ttt3d *TicTacToe3D) machineMove() {
	// loop over dimenions/axes and launch goroutines
	//   go machineMoveDimension()
	// loop over dimensions to collect moves
	//   moveCell := <-dimMoves
	//   store cell moves by priority in int list
	// select highest priority move and assign to vecMoves

	// create move channel for MoveCell struct
	moveCell := make(chan MoveCell)
	// prioritized cell moves
	var cellMoves [movePriorities]int
	for i := range cellMoves {
		// assign to invalid cell
		cellMoves[i] = -1
	}
	move := MoveCell{}

	// loop over the three dimensions/axes and launch goroutines
	for dim := range planeDim {
		// run move on each axes's planes, each axis has 3 planes
		go ttt3d.machineMoveDimension(dim, moveCell)
	}

	// run machine move on non-axis planes from diagonal corners and diagonal edges
	// and goes through center cell 13
	go ttt3d.machineMoveNonAxisPlane(moveCell)

	// loop to collect machine moves from axes planes and non-Axis planes
	for range planeDim + 1 {
		move = <-moveCell
		cellMoves[move.priority] = move.position
	}

	// find the highest priority move and assign to vecMoves
	for i := range cellMoves {
		if cellMoves[i] >= 0 {
			ttt3d.vecMoves[cellMoves[i]] = "machine"
			break
		}
	}
}

// play the game, get user move and machine move
func (ttt3d *TicTacToe3D) playTicTacToe(moveposition int, viewmove string) (string, error) {

	var status string
	// open movepositions file and store the existing moves
	f, err := os.Open(filepath.Join(dataDir, movepositions))
	if err != nil {
		fmt.Printf("open %s error: %v\n", movepositions, err.Error())
		return "", fmt.Errorf("open %s error: %v", movepositions, err.Error())
	} else {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			items := strings.Split(line, ",")
			position, err := strconv.Atoi(items[0])
			if err != nil {
				fmt.Printf("Conversion to int of %s error: %v\n", items[0], err)
				return "", fmt.Errorf("conversion to int of %s error: %v", items[0], err)
			}
			player := items[1]
			// store player move
			ttt3d.vecMoves[position] = player
		}
		if err = scanner.Err(); err != nil {
			fmt.Printf("scanner error: %s\n", err.Error())
			return "", fmt.Errorf("scanner error: %v", err)
		}
	}

	if viewmove == "move" {
		// store user's position
		ttt3d.vecMoves[moveposition] = "user"

		// determine if game is over
		status = ttt3d.gameStatus()

		// continue play
		if status == "continue" {
			// determine machine move and insert into ttt3d.vecMoves
			ttt3d.machineMove()

			// determine if game over:  win lose, tie
			status = ttt3d.gameStatus()
		}
		// viewmove == "view"
	} else {
		// determine if game is over
		status = ttt3d.gameStatus()
	}

	switch status {
	case "win":
		ttt3d.plot.GameResult = "gamewin"
		var plane [3]string
		for i, cell := range ttt3d.cells {
			quo := cell / planeDim2
			switch quo {
			case 0:
				plane[i] = "A"
			case 1:
				plane[i] = "B"
			default:
				plane[i] = "C"
			}
		}
		// enter status of game in plot.Status
		ttt3d.plot.Status = fmt.Sprintf("Game status: %s, winning cells: %s-%d, %s-%d, %s-%d",
			status, plane[0], ttt3d.cells[0]%planeDim2+1,
			plane[1], ttt3d.cells[1]%planeDim2+1,
			plane[2], ttt3d.cells[2]%planeDim2+1)
	case "lose":
		ttt3d.plot.GameResult = "gamelose"
		var plane [3]string
		for i, cell := range ttt3d.cells {
			quo := cell / planeDim2
			switch quo {
			case 0:
				plane[i] = "A"
			case 1:
				plane[i] = "B"
			default:
				plane[i] = "C"
			}
		}
		// enter status of game in plot.Status
		ttt3d.plot.Status = fmt.Sprintf("Game status: %s, winning cells: %s-%d, %s-%d, %s-%d",
			status, plane[0], ttt3d.cells[0]%planeDim2+1,
			plane[1], ttt3d.cells[1]%planeDim2+1,
			plane[2], ttt3d.cells[2]%planeDim2+1)
	case "draw":
		ttt3d.plot.GameResult = "gamedraw"
		// enter status of game in plot.Status
		ttt3d.plot.Status = fmt.Sprintf("Game status: %s", status)
	default:
		ttt3d.plot.GameResult = "gamecontinue"
		// enter status of game in plot.Status
		ttt3d.plot.Status = fmt.Sprintf("Game status: %s", status)
	}

	// store the moves in file
	f, err = os.Create(path.Join(dataDir, movepositions))
	if err != nil {
		fmt.Printf("os.Create() file %s error: %v\n", path.Join(movepositions), err)
		return "", fmt.Errorf("os.Create() file %s error: %v", path.Join(movepositions), err)
	}
	defer f.Close()

	// save TicTacToe3D (position,player), position = {1-9}, player = {none, user, machine}
	for i := range ttt3d.vecMoves {
		fmt.Fprintf(f, "%d,%s\n", i, ttt3d.vecMoves[i])
	}

	return status, nil
}

// handlePlayTicTacToe plays Tic-Tac-Toe
func handlePlayTicTacToe(w http.ResponseWriter, r *http.Request) {

	var (
		plot         PlotT
		ttt3d        *TicTacToe3D
		status       string
		plane        int
		movePosition int
		axis         int
	)

	// Get the axis
	txt := r.FormValue("axisplane")
	switch txt {
	case "axisi":
		axis = 0
	case "axisj":
		axis = 1
	case "axisk":
		axis = 2
	}

	// create TicTacToe3D instance to hold state
	ttt3d, err := newTicTacToe3D(&plot, axis)
	if err != nil {
		fmt.Printf("newMLP() error: %v\n", err)
		plot.Status = fmt.Sprintf("newTicTacToe error: %v", err.Error())
		// Write to HTTP using template and grid
		if err := tmplTicTacToe3D.Execute(w, plot); err != nil {
			log.Fatalf("Write to HTTP output using template with error: %v\n", err)
		}
		return
	}

	// Get the plane
	txt = r.FormValue("planeselect")
	switch txt {
	case "planeA":
		txt = r.FormValue("movepositionA")
		plane = 0
	case "planeB":
		txt = r.FormValue("movepositionB")
		plane = 1
	case "planeC":
		txt = r.FormValue("movepositionC")
		plane = 2
	}

	// Get view/move action
	viewmove := r.FormValue("viewmove")

	// Need move position to play the game, otherwise start a new one and
	// delete the old moves
	if viewmove == "move" && (len(txt) == 0 || txt == "startnewgame") {
		// Delete the old moves from previous game
		// ignore error if file doesn't exist
		os.Remove(filepath.Join(dataDir, movepositions))
		// initialize vecMoves player to none
		for i := range ttt3d.vecMoves {
			ttt3d.vecMoves[i] = "none"
		}
		// store the moves in file
		f, err := os.Create(path.Join(dataDir, movepositions))
		if err != nil {
			fmt.Printf("os.Create() file %s error: %v\n", path.Join(movepositions), err)
			plot.Status = fmt.Sprintf("os.Create() file %s error: %v", path.Join(movepositions), err)
			// Write to HTTP using template and grid
			if err := tmplTicTacToe3D.Execute(w, plot); err != nil {
				log.Fatalf("Write to HTTP output using template with error: %v\n", err)
			}
			return
		}
		defer f.Close()

		// save TicTacToe3D (position,player), position = {1-9}, player = {none, user, machine}
		for i := range ttt3d.vecMoves {
			fmt.Fprintf(f, "%d,%s\n", i, ttt3d.vecMoves[i])
		}

		ttt3d.plot.Status = "Enter next move or change axis planes to view and Submit"
	} else {
		if viewmove == "move" {
			movePosition, err = strconv.Atoi(txt)
			if err != nil {
				fmt.Printf("Move position int conversion error: %v\n", err)
				plot.Status = fmt.Sprintf("Move position conversion to int error: %v", err.Error())
				// Write to HTTP using template and grid
				if err := tmplTicTacToe3D.Execute(w, plot); err != nil {
					log.Fatalf("Write to HTTP output using template with error: %v\n", err)
				}
				return
			}

			//movePosition = plane*planeDim2 + movePosition - 1
			movePosition = cellMap[axis][plane][movePosition-1]
		}
		// Insert user's move, make machine move in response
		status, err = ttt3d.playTicTacToe(movePosition, viewmove)
		if err != nil {
			fmt.Printf("playTicTacToe() error: %v\n", err)
			plot.Status = fmt.Sprintf("playTicTacToe() error: %v", err.Error())
			// Write to HTTP using template and grid
			if err := tmplTicTacToe3D.Execute(w, plot); err != nil {
				log.Fatalf("Write to HTTP output using template with error: %v\n", err)
			}
			return
		}
	}

	// Put TicTacToe3D game moves in PlotT grid
	err = ttt3d.gridFill(status, axis)
	if err != nil {
		fmt.Printf("gridFillInterp() error: %v\n", err)
		plot.Status = fmt.Sprintf("gridFillInterp() error: %v", err.Error())
		// Write to HTTP using template and grid
		if err := tmplTicTacToe3D.Execute(w, plot); err != nil {
			log.Fatalf("Write to HTTP output using template with error: %v\n", err)
		}
		return
	}

	// Construct the y-axis labels
	ttt3d.plot.Ylabel = make([]string, ylabels)
	y := []string{"C", "B", "A"}
	for i := range ttt3d.plot.Ylabel {
		ttt3d.plot.Ylabel[i] = y[i]
	}

	// Disallow any more entries for this game by disabling all select options
	gameOver := status == "win" || status == "lose"

	// After moves, disable positions that have user or machine
	if gameOver || ttt3d.vecMoves[0] != "none" {
		ttt3d.plot.Disable1 = "disabled"
	} else {
		ttt3d.plot.Disable1 = ""
	}
	if gameOver || ttt3d.vecMoves[1] != "none" {
		ttt3d.plot.Disable2 = "disabled"
	} else {
		ttt3d.plot.Disable2 = ""
	}
	if gameOver || ttt3d.vecMoves[2] != "none" {
		ttt3d.plot.Disable3 = "disabled"
	} else {
		ttt3d.plot.Disable3 = ""
	}
	if gameOver || ttt3d.vecMoves[3] != "none" {
		ttt3d.plot.Disable4 = "disabled"
	} else {
		ttt3d.plot.Disable4 = ""
	}
	if gameOver || ttt3d.vecMoves[4] != "none" {
		ttt3d.plot.Disable5 = "disabled"
	} else {
		ttt3d.plot.Disable5 = ""
	}
	if gameOver || ttt3d.vecMoves[5] != "none" {
		ttt3d.plot.Disable6 = "disabled"
	} else {
		ttt3d.plot.Disable6 = ""
	}
	if gameOver || ttt3d.vecMoves[6] != "none" {
		ttt3d.plot.Disable7 = "disabled"
	} else {
		ttt3d.plot.Disable7 = ""
	}
	if gameOver || ttt3d.vecMoves[7] != "none" {
		ttt3d.plot.Disable8 = "disabled"
	} else {
		ttt3d.plot.Disable8 = ""
	}
	if gameOver || ttt3d.vecMoves[8] != "none" {
		ttt3d.plot.Disable9 = "disabled"
	} else {
		ttt3d.plot.Disable9 = ""
	}

	if gameOver || ttt3d.vecMoves[9] != "none" {
		ttt3d.plot.Disable11 = "disabled"
	} else {
		ttt3d.plot.Disable11 = ""
	}
	if gameOver || ttt3d.vecMoves[10] != "none" {
		ttt3d.plot.Disable12 = "disabled"
	} else {
		ttt3d.plot.Disable12 = ""
	}
	if gameOver || ttt3d.vecMoves[11] != "none" {
		ttt3d.plot.Disable13 = "disabled"
	} else {
		ttt3d.plot.Disable13 = ""
	}
	if gameOver || ttt3d.vecMoves[12] != "none" {
		ttt3d.plot.Disable14 = "disabled"
	} else {
		ttt3d.plot.Disable14 = ""
	}
	if gameOver || ttt3d.vecMoves[13] != "none" {
		ttt3d.plot.Disable15 = "disabled"
	} else {
		ttt3d.plot.Disable15 = ""
	}
	if gameOver || ttt3d.vecMoves[14] != "none" {
		ttt3d.plot.Disable16 = "disabled"
	} else {
		ttt3d.plot.Disable16 = ""
	}
	if gameOver || ttt3d.vecMoves[15] != "none" {
		ttt3d.plot.Disable17 = "disabled"
	} else {
		ttt3d.plot.Disable17 = ""
	}
	if gameOver || ttt3d.vecMoves[16] != "none" {
		ttt3d.plot.Disable18 = "disabled"
	} else {
		ttt3d.plot.Disable18 = ""
	}
	if gameOver || ttt3d.vecMoves[17] != "none" {
		ttt3d.plot.Disable19 = "disabled"
	} else {
		ttt3d.plot.Disable19 = ""
	}

	if gameOver || ttt3d.vecMoves[18] != "none" {
		ttt3d.plot.Disable21 = "disabled"
	} else {
		ttt3d.plot.Disable21 = ""
	}
	if gameOver || ttt3d.vecMoves[19] != "none" {
		ttt3d.plot.Disable22 = "disabled"
	} else {
		ttt3d.plot.Disable22 = ""
	}
	if gameOver || ttt3d.vecMoves[20] != "none" {
		ttt3d.plot.Disable23 = "disabled"
	} else {
		ttt3d.plot.Disable23 = ""
	}
	if gameOver || ttt3d.vecMoves[21] != "none" {
		ttt3d.plot.Disable24 = "disabled"
	} else {
		ttt3d.plot.Disable24 = ""
	}
	if gameOver || ttt3d.vecMoves[22] != "none" {
		ttt3d.plot.Disable25 = "disabled"
	} else {
		ttt3d.plot.Disable25 = ""
	}
	if gameOver || ttt3d.vecMoves[23] != "none" {
		ttt3d.plot.Disable26 = "disabled"
	} else {
		ttt3d.plot.Disable26 = ""
	}
	if gameOver || ttt3d.vecMoves[24] != "none" {
		ttt3d.plot.Disable27 = "disabled"
	} else {
		ttt3d.plot.Disable27 = ""
	}
	if gameOver || ttt3d.vecMoves[25] != "none" {
		ttt3d.plot.Disable28 = "disabled"
	} else {
		ttt3d.plot.Disable28 = ""
	}
	if gameOver || ttt3d.vecMoves[26] != "none" {
		ttt3d.plot.Disable29 = "disabled"
	} else {
		ttt3d.plot.Disable29 = ""
	}

	// Execute data on HTML template
	// Write to HTTP using template and grid
	if err := tmplTicTacToe3D.Execute(w, ttt3d.plot); err != nil {
		log.Fatalf("Write to HTTP output using template with error: %v\n", err)
	}
}

// map plane cells in each axis to the actual cell number
func createCellMaps() {
	const (
		naxes   = 3
		nplanes = 3
		dim     = 3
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
			}
		}
	}

	// allocate
	cellMap = make([][][](int), naxes)
	for i := range cellMap {
		cellMap[i] = make([][](int), nplanes)
		for j := range cellMap[i] {
			cellMap[i][j] = make([](int), ncells/3)
		}
	}

	cellMapReverse = make([][]Location, naxes)
	for i := range cellMapReverse {
		cellMapReverse[i] = make([]Location, ncells)
	}

	// set the cell for each axis i, j, k = 0, 1, 2

	// first axis, planes in j-k, normal to i
	for i := range dim {
		for j := range dim {
			for k := range dim {
				cellMap[0][i][j*dim+k] = tictactoe3d[i][j][k]
				cellMapReverse[0][tictactoe3d[i][j][k]] = Location{plane: i, cell: j*dim + k}
			}
		}
	}
	// second axis, planes in i-k, normal to j
	for j := range dim {
		for i := range dim {
			for k := range dim {
				cellMap[1][j][i*dim+k] = tictactoe3d[i][j][k]
				cellMapReverse[1][tictactoe3d[i][j][k]] = Location{plane: j, cell: i*dim + k}
			}
		}
	}

	// third axis, planes in i-j, normal to k
	for k := range dim {
		for i := range dim {
			for j := range dim {
				cellMap[2][k][i*dim+j] = tictactoe3d[i][j][k]
				cellMapReverse[2][tictactoe3d[i][j][k]] = Location{plane: k, cell: i*dim + j}
			}
		}
	}
}

// dimension-plane moves
func createDimPlaneMoves() {
	dimPlaneMoves = make([][][]string, planeDim)
	for i := range dimPlaneMoves {
		dimPlaneMoves[i] = make([][]string, planeDim)
		for j := range dimPlaneMoves[i] {
			dimPlaneMoves[i][j] = make([]string, planeDim2)
		}
	}
}

// executive creates the HTTP handlers, listens and serves
func main() {
	// create cell maps for each axis's planes for the game status
	createCellMaps()

	// create move containers for dimension and plane
	createDimPlaneMoves()

	// Set up HTTP servers with handlers for plying Tic Tac Toe

	// Create HTTP handler for playing the game
	http.HandleFunc(patternTicTacToe, handlePlayTicTacToe)
	fmt.Printf("Tic-Tac-Toe3D Server listening on %v.\n", addr)
	http.ListenAndServe(addr, nil)
}
