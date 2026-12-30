def solve(n):
    mod = 50515093
    first = 290797**2 % mod
    x = minimum = first
    period = pos = 1
    while period < n:
        x = x*x % mod
        if x == first:
            break
        period += 1
        if x < minimum:
            minimum, pos = x, period

    # Subtract the global minimum. At a zero the suffix stack resets.
    answer = minimum * (n * (n+1) // 2)
    cycles, tail = divmod(n - pos, period)
    stack = []
    suffix = subtotal = 0
    x = first
    for i in range(1, min(n, pos + period) + 1):
        value, count = x - minimum, 1
        while stack and stack[-1][0] >= value:
            old, size = stack.pop()
            suffix -= old * size
            count += size
        if value:
            stack.append((value, count))
            suffix += value * count
        subtotal += suffix
        if i == pos:
            answer += subtotal
            subtotal = 0
        if i == pos + tail:
            answer += subtotal
        x = x*x % mod
    return answer + cycles * subtotal


if __name__ == "__main__":
    print(solve(2_000_000_000))
