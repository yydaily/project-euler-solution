def solve(n):
    total = 0
    size = 1
    while n:
        k = min(n, size)
        place = 1
        while place <= size:
            count = k
            if place < size:
                cycles, tail = divmod(k, 4*place)
                count -= cycles*place + min(tail, place)
            total += 6*place*count
            place *= 4
        n -= k
        size *= 4
    return total % 1_000_000_007


if __name__ == "__main__":
    print(solve(1000000000000000000))
