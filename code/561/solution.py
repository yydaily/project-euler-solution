def factorial_twos(n):
    return n - bin(n).count("1")


def solve(n):
    return 904961*factorial_twos((n+1)//2) + factorial_twos(n//2)


if __name__ == "__main__":
    print(solve(10**12))
