def solve(m):
    used = bytearray(m+2)
    diff = bytearray(m+2)
    skew = bytearray(3*m+3)
    origin = 2*m
    used[0] = diff[0] = skew[origin] = 1
    gap = positive = negative = 1
    total = 0
    for x in range(1, m//2+1):
        if used[x]:
            continue
        while diff[gap]:
            gap += 1
        while skew[origin+positive]:
            positive += 1
        while skew[origin-negative]:
            negative += 1
        y = x+gap
        while y <= m-x:
            if 2*x-negative < y < 2*x+positive:
                y = 2*x+positive
                continue
            if not (used[y] or diff[y-x] or skew[origin+y-2*x]
                    or skew[origin+x-2*y]):
                used[y] = diff[y-x] = 1
                skew[origin+y-2*x] = skew[origin+x-2*y] = 1
                total += x+y
                break
            y += 1
    return total


if __name__ == "__main__":
    print(solve(10**7))
