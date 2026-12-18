from collections import deque

START = ".RBB" "RRBB" "RRBB" "RRBB"
TARGET = ".BRB" "BRBR" "RBRB" "BRBR"
MOD = 100_000_007


def moves(board):
    blank = board.index(".")
    # The letter describes the tile, which moves opposite to the blank.
    for step, letter in ((1, "L"), (-1, "R"), (4, "U"), (-4, "D")):
        tile = blank + step
        if not 0 <= tile < 16 or (abs(step) == 1 and tile // 4 != blank // 4):
            continue
        cells = list(board)
        cells[blank], cells[tile] = cells[tile], cells[blank]
        yield "".join(cells), letter


def solve():
    distance = {TARGET: 0}
    queue = deque([TARGET])
    while START not in distance:
        board = queue.popleft()
        for nxt, _ in moves(board):
            if nxt not in distance:
                distance[nxt] = distance[board] + 1
                queue.append(nxt)

    def visit(board, checksum):
        if board == TARGET:
            return checksum
        # Reduce each path's checksum, but not the sum over paths.
        return sum(visit(nxt, (243 * checksum + ord(letter)) % MOD)
                   for nxt, letter in moves(board)
                   if distance.get(nxt) == distance[board] - 1)

    return visit(START, 0)


if __name__ == "__main__":
    print(solve())
