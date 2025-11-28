# Generate the hexadecimal representations of the starting board positions 
# for different pieces and colors
# i COULD just look them up, but this is more fun
# Plus, i can always modify this if I want funnier starting positions. 
def generateAll():
    def empty_board():
        return [[0 for _ in range(8)] for _ in range(8)]
    def generate(board):
        res = []
        for row in board:
            res.append(''.join(list(map(str, row))))
        return hex(int(''.join(res), 2))
    white_pawns = [
        [1 if i == 6 else 0 for _ in range(8)] for i in range(8)
    ]
    white_king = empty_board()
    white_queen = empty_board()
    white_rooks = empty_board()
    white_knights = empty_board()
    white_bishops = empty_board()
    white_rooks[7][0] = 1
    white_rooks[7][7] = 1
    white_knights[7][1] = 1
    white_knights[7][6] = 1
    white_bishops[7][2] = 1
    white_bishops[7][5] = 1
    white_queen[7][3] = 1
    white_king[7][4] = 1

    print('white pawns', generate(white_pawns))
    print('white rooks', generate(white_rooks))
    print('white knights', generate(white_knights))
    print('white bishops', generate(white_bishops))
    print('white queen', generate(white_queen))
    print('white king', generate(white_king))

    black_pawns = [
        [1 if i == 1 else 0 for _ in range(8)] for i in range(8)
    ]
    black_king = empty_board()
    black_queen = empty_board()
    black_rooks = empty_board()
    black_knights = empty_board()
    black_bishops = empty_board()
    black_rooks[0][0] = 1
    black_rooks[0][7] = 1
    black_knights[0][1] = 1
    black_knights[0][6] = 1
    black_bishops[0][2] = 1
    black_bishops[0][5] = 1
    black_queen[0][3] = 1
    black_king[0][4] = 1

    print('black pawns', generate(black_pawns))
    print('black rooks', generate(black_rooks))
    print('black knights', generate(black_knights))
    print('black bishops', generate(black_bishops))
    print('black queen', generate(black_queen))
    print('black king', generate(black_king))
generateAll()