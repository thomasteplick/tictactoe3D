<h3> 
A Game of Tic-Tac-Toe in Three Dimensions:  User Against the Machine
</h3>
<p>
This is a web application written in Go that make use of the html/template package to dynamically
create the web page. Start the web server at bin\tictactoe3D.exe and connect to it from your web browser
at http://127.0.0.1:8080/tictactoe3D. The program plays the game Tic-Tac-Toe in three dimensions.  
The user submits moves using numbered cells in a system of three grids or planes.
The machine makes a move in response.  The goal is to have three X or O in
a row, column, or diagonal in any of the planes of the Cartesian coordinate system. 
The X or O are displayed with blue or red background colors corresponding to the user
and the machine, respectively.  Upon creating three-in-a-row, -column, or -diagonal, 
a yellow line is drawn through the cells involved in the match.  The machine's strategy for choosing
a move has the following priorities:
<ol>
	<li>If a row, column, or diagonal has two Os and a space, move to the space</li>
	<li>If a row, column, or diagonal has two Xs and a space, move to the space</li>
	<li>If a row, column, or diagonal has one O and two spaces, move to one of the spaces</li>
	<li>If the center cell of the 3-D object (B-5) is a space, move to the center cell
	<li>Move to the center of a plane cell (5) if it is a space</li>
	<li>Move to a corner cell if it is a space</li>
	<li>Move to a side cell that is a space</li>
	<li>No move possible because the plane is completely occupied
</ol>
Once a position is chosen it cannot be changed; it is disabled in the select lists.
Begin a game by selecting a plane, A, B, or C, using the radio buttons.
Select a cell, 1-9, in that plane from the drop-down select lists.  Start a new 
game by selecting <i>Start a new game</i> in the chosen plane's drop-down select list.
By selecting <i>Change Axis Planes to View</i> you can view the plot grid along a
different axis, giving you a different perspective of the moves.  It may be easier
to determine the next move to make if viewing planes orthogonal to a different axis.
<b>The player who occupies the center cell has the greatest chance of winning.</b>
</p>

<p>
The program uses three goroutines to scan each rectangular coordinate axis's planes and another goroutine
to scan non-coordinate axes planes for three-in-a-row, -column, -diagonal matches.  The Cartesian coordinate
axes each have three planes that are normal to the coordinate axis (i, j, k).  The non-coordinate axis goroutine has six
planes that are normal to it.  In total, there are 17 goroutines that are used to scan for
row, column, or diagonal matches.  There are separate goroutines for checking game status and goroutines
for making machine moves in response to the user's moves.  These worker goroutines communicate to
the parent goroutines via channels.  Therefore the goroutines communicate with each other using channels
and not with synchronization primitives such as mutexes and condition variables.  This is in line with Go's
motto of <i>share data by communicating</i> and not <i>communicate by sharing data</i>.
</p>
<img width="204" height="159" alt="image" src="https://github.com/user-attachments/assets/d6be0d30-ad31-4bb1-bd89-7e74ce41c6e2" />
<h4>Start of the game showing empty cells and the plane/cell numbering system used.</h4>
<img width="1141" height="681" alt="image" src="https://github.com/user-attachments/assets/60b04681-a0a4-4090-8651-9913477331be" />
<h4>Game after several moves.  User is blue X and machine is red O.</h4>
<img width="1141" height="682" alt="image" src="https://github.com/user-attachments/assets/4fcd7af3-0f1b-486a-bdfd-c199299afc72" />
<h4>Machine wins the game showing matching cells with yellow line.</h4>
<img width="1139" height="683" alt="image" src="https://github.com/user-attachments/assets/fb8cb701-ea3a-4b28-83c8-a17440e0bded" />
<h4>User wins the game showing matching cells with yellow line, axis i.
<img width="1138" height="685" alt="image" src="https://github.com/user-attachments/assets/d2c3d9ca-a4b1-448d-a77c-404060b0178c" />
<h4>Different view of the user's win by choosing axis j</h4>
<img width="1144" height="683" alt="image" src="https://github.com/user-attachments/assets/c0c0ae49-b13b-4d3d-b1a8-dcb70ae3b200" />
<h4>Different view of the user's win by choosing axis k</h4>
<img width="1142" height="685" alt="image" src="https://github.com/user-attachments/assets/4c7d75da-1679-4c5a-9f7c-8947f23039e6" />
