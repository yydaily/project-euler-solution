from pathlib import Path


CANDIDATE_COUNT = [bin(mask).count("1") for mask in range(1 << 10)]


def solve(grid):
    rows, cols, boxes = [0] * 9, [0] * 9, [0] * 9
    empty = []
    for pos, digit in enumerate(grid):
        r, c = divmod(pos, 9)
        box = r // 3 * 3 + c // 3
        if digit:
            rows[r] |= 1 << digit
            cols[c] |= 1 << digit
            boxes[box] |= 1 << digit
        else:
            empty.append((pos, r, c, box))

    def search():
        best, count = None, 10
        for index, cell in enumerate(empty):
            pos, r, c, box = cell
            mask = 0x3FE & ~(rows[r] | cols[c] | boxes[box])
            if not mask:
                return False
            size = CANDIDATE_COUNT[mask]
            if size < count:
                best, choices, count = index, mask, size
                if count == 1:
                    break
        if best is None:
            return True

        cell = empty.pop(best)
        pos, r, c, box = cell
        while choices:
            bit = choices & -choices
            choices ^= bit
            grid[pos] = bit.bit_length() - 1
            rows[r] |= bit
            cols[c] |= bit
            boxes[box] |= bit
            if search():
                return True
            rows[r] ^= bit
            cols[c] ^= bit
            boxes[box] ^= bit
            grid[pos] = 0
        empty.insert(best, cell)
        return False

    if not search():
        raise ValueError("Unsolvable grid")
    return 100 * grid[0] + 10 * grid[1] + grid[2]


if __name__ == "__main__":
    lines = Path(__file__).with_name("in").read_text().splitlines()
    digits = [int(c) for line in lines if not line.startswith("Grid") for c in line]
    print(sum(solve(digits[i:i + 81]) for i in range(0, len(digits), 81)))
