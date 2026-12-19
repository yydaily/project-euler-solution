def seeds():
    result = []
    for n in range(10000):
        x = 0
        while True:
            y = pow(n, x + 10000, 10000)
            if x == y:
                break
            x = y
        result.append(x)
    return result


def fixed(n, table):
    if n % 10 == 0:
        return 0
    x = table[n % 10000]
    for m in (10**4, 10**5, 10**6, 10**7, 10**8):
        x = pow(n, x + m, 10*m)
    return x


if __name__ == "__main__":
    table = seeds()
    print(sum(fixed(n, table) for n in range(2, 1_000_001)))
