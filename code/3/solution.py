def largest_prime_factor(n):
    largest = 2
    while n % 2 == 0:
        n //= 2

    d = 3
    while d * d <= n:
        while n % d == 0:
            largest = d
            n //= d
        d += 2

    # Any remaining factor greater than 1 must be prime.
    return n if n > 1 else largest


if __name__ == "__main__":
    print(largest_prime_factor(600851475143))
