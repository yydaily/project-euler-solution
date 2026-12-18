def sides(first, last):
    phi = list(range(last + 1))
    for p in range(2, last + 1):
        if phi[p] == p:
            for j in range(p, last + 1, p):
                phi[j] -= phi[j] // p
    # A reduced denominator contributes once if it divides some polygon size.
    return sum(phi[d] for d in range(1, last + 1) if last // d > (first - 1) // d)


if __name__ == "__main__":
    print(sides(1864, 1909))
