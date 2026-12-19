def best(k):
    value, start = 0, 0
    for exponent in range(k.bit_length()-1, 1, -1):
        if (exponent+1)*k <= value:
            break
        d = 2
        while d**exponent <= k:
            base = d**exponent
            scale = k//base
            candidate = scale*(d*base-(d-1)**(exponent+1))
            if candidate > value:
                value, start = candidate, base*scale
            d += 1
    return value, start


def solve(n):
    total = 0
    while n >= 4:
        value, start = best(n)
        if (n-start) % 2 == 0:
            total += value if n % 2 == 0 else -value
        n = start-1
    return total


if __name__ == "__main__":
    print(solve(10**17))
