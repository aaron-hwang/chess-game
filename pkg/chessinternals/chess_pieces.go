package chessinternals

type ChessPiece int

const (
	Pawn ChessPiece = iota
	Knight
	Bishop
	Rook
	Queen
	King
)

var PieceValue = map[ChessPiece]int{Pawn: 1, Knight: 3, Bishop: 3, Rook: 5, Queen: 9, King: 100}

type ChessColor int

const (
	White ChessColor = iota
	Black
)
