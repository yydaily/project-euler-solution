def optimum():
    # The middle-element construction for n = 6 gives a search ceiling of 255.
    best_sum = 115 + 7 * 20 + 1
    best = None
    a = [0] * 7

    def search(i, start, total, sums):
        nonlocal best_sum, best
        if i == 7:
            best_sum, best = total, a.copy()
            return

        left = 7 - i
        x = start
        while total + left * x + left * (left - 1) // 2 < best_sum:
            # Complete the prefix as cheaply as possible: x, x+1, ...
            for j in range(i, 7):
                a[j] = x + j - i
            for k in range(1, min(i, 3) + 1):
                if sum(a[:k + 1]) <= sum(a[-k:]):
                    return
            shifted = sums << x
            if not sums & shifted:
                search(i + 1, x + 1, total + x, sums | shifted)
            x += 1

    search(0, 1, 0, 1)
    return best


print("".join(map(str, optimum())))
