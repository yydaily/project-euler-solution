def first(a, b):
    # Away from factors of 6a, the two congruences give one linear root.
    step = a**6+27*b*b
    small = [p for p in (2, 3, 5, 7, 11, 13, 17) if 6*a % p == 0]
    for p in small:
        while step % p == 0:
            step //= p
    roots = [-(a**3+3*b)*pow(2*a*a, -1, step) % step]

    # At each remaining prime retain every root at the highest attainable power.
    for p in small:
        power = p
        while True:
            lifted = []
            for r in roots:
                for x in range(r, r+p*step, step):
                    if (pow(x, 3, power)+b) % power == 0 and (
                            pow(x+a, 3, power)+b) % power == 0:
                        lifted.append(x)
            if not lifted:
                break
            roots = lifted
            step *= p
            power *= p
    return min(roots)


def solve(m, n):
    return sum(first(a, b) for a in range(1, m+1) for b in range(1, n+1))


if __name__ == "__main__":
    print(solve(18, 1900))
