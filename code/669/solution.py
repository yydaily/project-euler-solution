def seat(n, position):
    b, f = 1, 2
    while f < n:
        b, f = f, b+f
    r = n-position
    z = (r+1)//2 * b % n
    return z if r % 2 else n-z


if __name__ == "__main__":
    print(seat(99194853094755497, 10**16))
