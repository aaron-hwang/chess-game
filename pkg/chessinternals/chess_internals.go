package chessinternals

// Struct that represents all the information in a chess game.
type ChessGame struct {
	board *ChessBoard
}

func NewChessGame() *ChessGame {
	return &ChessGame{board: NewChessboard()}
}
