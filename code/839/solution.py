from numba import njit


@njit
def solve(n):
    stack = [(0, 0)]
    seed = 290797
    for _ in range(n):
        total, size = seed, 1
        while stack[-1][0] > total//size:
            height, count = stack.pop()
            total += height*count
            size += count
        q, rem = divmod(total, size)
        count = size-rem
        if len(stack) > 1 and stack[-1][0] == q:
            count += stack.pop()[1]
        stack.append((q, count))
        if rem:
            stack.append((q+1, rem))
        seed = seed*seed % 50515093

    # Replay the input and count the flow across every boundary.
    seed = 290797
    surplus = moves = 0
    for height, count in stack:
        for _ in range(count):
            surplus += seed-height
            moves += surplus
            seed = seed*seed % 50515093
    return moves


if __name__ == "__main__":
    print(solve(10000000))
