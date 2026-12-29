def divisor_count(n):
    count = 1
    d = 2
    while d * d <= n:
        exponent = 0
        while n % d == 0:
            n //= d
            exponent += 1
        count *= exponent + 1
        d += 1 if d == 2 else 2
    return 2 * count if n > 1 else count


if __name__ == "__main__":
    n = 1
    left = 1  # The right factor becomes the next left factor.
    while True:
        b = n + 1
        if b % 2 == 0:
            b //= 2
        right = divisor_count(b)
        if left * right > 500:
            print(n * (n + 1) // 2)
            break
        left = right
        n += 1
