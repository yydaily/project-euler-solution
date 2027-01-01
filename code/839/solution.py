from numba import njit


@njit
def solve(n):
    stack = [(0, 0)]
    seed, twice = 290797, 0
    for _ in range(n):
        total, size = seed, 1
        while stack[-1][0]*size > total:
            height, count = stack.pop()
            twice += count*(height*size-total)
            total += height*count
            size += count
        q, rem = divmod(total, size)
        twice += rem*(size-rem)
        count = size-rem
        if len(stack) > 1 and stack[-1][0] == q:
            count += stack.pop()[1]
        stack.append((q, count))
        if rem:
            stack.append((q+1, rem))
        seed = seed*seed % 50515093
    return twice//2


if __name__ == "__main__":
    print(solve(10000000))
