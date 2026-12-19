from math import factorial

BLOCK = 1 << 24
MASK = BLOCK**2 - 1


def digits(n):
    twos = blocks = 0
    queries = []
    while n:
        q, r = divmod(n, BLOCK)
        blocks += q
        queries.append((r, q))
        n //= 2
        twos += n

    product, derivative, odd = 1, 0, 1
    result = 1 << (twos % 4)
    for r, q in sorted(queries + [(BLOCK, 0)]):
        while odd <= r:
            derivative = (derivative*odd + product) % BLOCK
            product = product*odd & MASK
            odd += 2
        if r < BLOCK:
            result = result*(product + (q*derivative % BLOCK)*BLOCK) & MASK
    return result * pow(product, blocks, MASK+1) & MASK


if __name__ == "__main__":
    print(f"{digits(factorial(20)):012X}")
