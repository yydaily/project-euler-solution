def divisor_count(value):
    result = 1
    p = 2
    while p * p <= value:
        exponent = 0
        while value % p == 0:
            value //= p
            exponent += 1
        result *= exponent + 1
        p = 3 if p == 2 else p + 2
    return result * (2 if value > 1 else 1)


def solutions(n):
    scale = 10**n
    total = 0
    for i in range(n + 1):
        for j in range(n + 1):
            two, five = 2**i, 5**j
            rest = scale // (two * five)
            # Coprime parts are {1, 2^i * 5^j} or {2^i, 5^j}.
            total += divisor_count(rest * (1 + two * five))
            if i and j:
                total += divisor_count(rest * (two + five))
    return total


if __name__ == "__main__":
    print(sum(solutions(n) for n in range(1, 10)))
