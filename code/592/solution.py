from math import factorial

BLOCK = 1 << 17
MASK = (1 << 48) - 1


def digits(n):
    twos = blocks = 0
    queries = []
    while n:
        q, r = divmod(n, BLOCK)
        blocks += q
        queries.append((r, q))
        n //= 2
        twos += n

    product, linear, quadratic, odd = 1, 0, 0, 1
    result = 1 << (twos % 4)
    for r, q in sorted(queries + [(BLOCK, 0)]):
        while odd <= r:
            # Low three coefficients of the product of (odd + q*BLOCK).
            quadratic = (quadratic*odd + linear*BLOCK) & MASK
            linear = (linear*odd + product*BLOCK) & MASK
            product = product*odd & MASK
            odd += 2
        if r < BLOCK:
            result = result*(product + q*(linear + q*quadratic)) & MASK
    return result * pow(product, blocks, MASK+1) & MASK


if __name__ == "__main__":
    print(f"{digits(factorial(20)):012X}")
