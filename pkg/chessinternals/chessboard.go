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
	return &ChessBoard{}
}

/*
Returns the index of the bitboard that should be used for a piece of color 'color', and
ChessPiece 'pieceType'.
*/
func BoardIndexOf(color ChessColor, pieceType ChessPiece) int {
	return (int(color) * 6) + int(pieceType)
}
