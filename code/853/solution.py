from math import isqrt


def fib(n):
    a, b = 0, 1
    for _ in range(n):
        a, b = b, a+b
    return a


def solve():
    target = fib(60)
    exclude = (fib(30), fib(20), fib(12))
    total = 0
    for d in range(1, isqrt(target)+1):
        if target % d:
            continue
        for n in {d, target//d}:
            if n < 10**9 and all(x % n for x in exclude):
                total += n
    return total


if __name__ == "__main__":
    print(solve())
