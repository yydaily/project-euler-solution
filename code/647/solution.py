from math import isqrt


def main():
    limit = 1000000000000
    total = 0
    d = 1
    while True:
        c = d-2
        # B = c^2 * (A-1) / (8*d), so both bounds constrain the same square.
        bound = min(limit, 1+8*d*limit//(c*c))
        m = (isqrt(bound)-1)//(2*d)
        if m == 0:
            break
        first = m*(m+1)//2
        squares = m*(m+1)*(2*m+1)//6
        total += m + (d+2)**2*((d*squares+first)//2)
        d += 2
    print(total)


if __name__ == "__main__":
    main()
