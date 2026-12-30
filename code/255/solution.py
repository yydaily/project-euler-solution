def steps(low, high, x):
    total = high - low + 1
    y = (x + (low + x - 1) // x) // 2
    end = (2 * y + 1 - x) * x
    while low <= high:
        last = high if end >= high else end
        if y != x:
            # Near convergence only y and y-1 can be fixed points.
            cut = y * (y - 1)
            if low > cut:
                total += last - low + 1
            elif low > (y - 1) * (y - 2):
                total += last - low + 1
                total += min(last, cut) - low + 1
            else:
                total += steps(low, last, y)
        if last == high:
            break
        low = last + 1
        y += 1
        end += 2 * x
    return total


if __name__ == "__main__":
    print(f"{steps(10**13, 10**14 - 1, 7_000_000) / (9 * 10**13):.10f}")
