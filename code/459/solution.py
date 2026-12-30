import numpy as np


def intervals(n, triangular):
    lengths = []
    k = 1
    while True:
        length = k*(k+1)//2 if triangular else k*k
        if length > n:
            break
        lengths.append(length)
        k += 1

    # All labels are <= the number of lengths. XOR preserves this bit width.
    size = 1 << len(lengths).bit_length()
    prefix = np.zeros(n+1, dtype=np.int32)
    seen = np.zeros(size, dtype=np.int32)
    all_indices = np.array(lengths, dtype=np.intp)
    prev = 0
    # Between successive lengths the active offsets and mex bound are fixed.
    for j, (low, high) in enumerate(zip(lengths, lengths[1:] + [n+1])):
        offsets = all_indices[:j+1]
        view = seen[:j+2]
        for i in range(low, high):
            seen[prev ^ prefix[i-offsets]] = i
            prev ^= (view != i).argmax()
            prefix[i] = prev

    # Reuse an index-sized buffer so bincount can read it directly.
    values = np.empty(n+1, dtype=np.intp)
    freq = np.zeros(size, dtype=np.int64)
    for width in lengths:
        np.bitwise_xor(prefix[width:], prefix[:-width], out=values[width:])
        freq += np.bincount(values[width:], minlength=size)
    return int(prefix[n]), {int(i): int(freq[i]) for i in np.flatnonzero(freq)}


def products(rows, cols):
    table = [[0]*cols for _ in range(rows)]
    for i in range(1, rows):
        for j in range(1, cols):
            if i & (i-1):
                value = table[i & -i][j] ^ table[i & (i-1)][j]
            elif j & (j-1):
                value = table[i][j & -j] ^ table[i][j & (j-1)]
            else:
                # Only pairs of basis bits require a mex.
                excluded = {table[a][j] ^ table[i][b] ^ table[a][b]
                            for a in range(i) for b in range(j)}
                value = 0
                while value in excluded:
                    value += 1
            table[i][j] = value
    return table


def solve(n):
    x, widths = intervals(n, False)
    y, heights = intervals(n, True)
    table = products(max(x, max(widths))+1, max(y, max(heights))+1)
    target = table[x][y]
    return sum(u*v for i, u in widths.items() for j, v in heights.items()
               if table[i][j] == target)


if __name__ == "__main__":
    print(solve(10**6))
