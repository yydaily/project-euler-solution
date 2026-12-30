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
    distances = [{START: 0}, {TARGET: 0}]
    layers = [[START], [TARGET]]
    meeting = deque([START] if START == TARGET else [])
    while not meeting:
        side = 0 if len(layers[0]) <= len(layers[1]) else 1
        current, other = distances[side], distances[1 - side]
        following = []
        # Finish the whole layer so all shortest-path intersections survive.
        for board in layers[side]:
            for nxt, _ in moves(board):
                if nxt in current:
                    continue
                current[nxt] = current[board] + 1
                following.append(nxt)
                if nxt in other:
                    meeting.append(nxt)
        layers[side] = following

    # Extend distances to the target along all shortest prefixes.
    forward, distance = distances
    while meeting:
        board = meeting.popleft()
        for nxt, _ in moves(board):
            if forward.get(nxt) == forward[board] - 1 and nxt not in distance:
                distance[nxt] = distance[board] + 1
                meeting.append(nxt)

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
