package chessinternals

import "github.com/aaron-hwang/chess-game-go/pkg/bitboard"

// A bitboard for a chessboard represents all 64 squares, where a bit of 1 means that
// The corresponding piece type and color has a piece there.
type ChessBoard struct {
	// There are 6 different pieces, and 2 different colors. 2 * 6 = 12
	Pieces [12]bitboard.Bitboard
}

// TODO: Initialize with default positions
func NewChessboard() *ChessBoard {
	board := ChessBoard{}
	// Initial values generated via metaprogramming with python.
	board.Pieces[BoardIndexOf(White, Pawn)] = 0xff00
	board.Pieces[BoardIndexOf(White, Knight)] = 0x42
	board.Pieces[BoardIndexOf(White, Bishop)] = 0x24
	board.Pieces[BoardIndexOf(White, Rook)] = 0x81
	board.Pieces[BoardIndexOf(White, Queen)] = 0x10
	board.Pieces[BoardIndexOf(White, King)] = 0x8

	board.Pieces[BoardIndexOf(Black, Pawn)] = 0xff000000000000
	board.Pieces[BoardIndexOf(Black, Knight)] = 0x4200000000000000
	board.Pieces[BoardIndexOf(Black, Bishop)] = 0x2400000000000000
	board.Pieces[BoardIndexOf(Black, Rook)] = 0x8100000000000000
	board.Pieces[BoardIndexOf(Black, Queen)] = 0x1000000000000000
	board.Pieces[BoardIndexOf(Black, King)] = 0x800000000000000
	return &board
}

/*
Returns the index of the bitboard that should be used for a piece of color 'color', and
ChessPiece 'pieceType'.
*/
func BoardIndexOf(color ChessColor, pieceType ChessPiece) int {
	return (int(color) * 6) + int(pieceType)
}
