def solve(limit):
    fib = [0, 1]
    while fib[-1] <= limit:
        fib.append(fib[-1]+fib[-2])
    blocks = [(k, fib[k-1]+fib[k+5]) for k in range(2, len(fib)-5, 2)]

    def extend(last, value):
        total = value
        for k, weight in blocks:
            if k <= last+1:
                continue
            if value+weight > limit:
                break
            total += extend(k+3, value+weight)
        return total

    # The integer 1 has no fractional part. The isolated pair at k=1 gives 2.
    return 1 + extend(0, 0) + (extend(1, 2) if limit >= 2 else 0)


if __name__ == "__main__":
    print(solve(10**10))
