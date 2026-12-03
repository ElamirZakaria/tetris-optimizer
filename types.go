package main

type Point struct {
	Row int
	Col int
}

type Tetromino struct {
	coords [4]Point
	label  byte
	height int
	width  int
}
