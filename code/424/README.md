## Kakuro

![Encrypted kakuro with its solution](0424_kakuro1.gif)

In a cryptic kakuro each white square contains a digit from 1 to 9. Every horizontal or vertical run must sum to the preceding clue with no repeated digit in that run. Letters A through J consistently encode the ten digits in some order.

The [200 puzzles](0424_kakuro200.txt) supplied by [KrazyDad](https://krazydad.com/) include both 5 by 5 and 6 by 6 boards. Each line describes one puzzle. The illustrated first puzzle is encoded as follows.

`6,X,X,(vCC),(vI),X,X,X,(hH),B,O,(vCA),(vJE),X,(hFE,vD),O,O,O,O,(hA),O,I,(hJC,vB),O,O,(hJC),H,O,O,O,X,X,X,(hJE),O,O,X`

The initial 6 or 7 is the grid width including an extra top row and left column for clues. Read the comma-separated entries in row order, treating parentheses as one entry. X marks a blocked cell, O an empty white cell, and A through J a white cell with an encoded digit.

Inside parentheses, h indicates a run to the right and v one below. A clue has one or two letters in decimal order. When both occur the horizontal clue comes first, as in (hFE,vD). The last entry ends at the line break.

Concatenate the decoded digits in order A through J. At least nine letters occur, so any missing letter gets the remaining digit. The example yields 8426039571 and the first ten answers sum to 64414157580. Find the sum of all 200 answers.

Run the programs from the directory containing the puzzle file.

[Project Euler #424](https://projecteuler.net/problem=424)
