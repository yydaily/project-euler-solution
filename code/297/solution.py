def total(limit):
    fib = [1, 2]
    # sums[i] counts all terms in representations below fib[i].
    sums = [0, 1]
    while fib[-1] < limit:
        sums.append(sums[-1] + sums[-2] + fib[-2])
        fib.append(fib[-1] + fib[-2])
    result = 0
    for f, count in zip(reversed(fib), reversed(sums)):
        if f <= limit:
            limit -= f
            result += count + limit
    return result


if __name__ == "__main__":
    print(total(10**17))
