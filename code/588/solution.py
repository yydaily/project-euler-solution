def solve():
    total = 0
    for k in range(1, 19):
        n = 10**k
        counts = [0] * 16
        counts[1] = 1
        while n:
            nxt = [0] * 16
            for mask, ways in enumerate(counts):
                if not ways:
                    continue
                value = mask
                if n & 1:
                    for j in range(1, 5):
                        value ^= mask << j
                for parity in range(2):
                    part = sum(((value >> (2*j+parity)) & 1) << j for j in range(4))
                    if part:
                        nxt[part] += ways
            counts = nxt
            n >>= 1
        total += sum(bin(mask).count("1") * ways for mask, ways in enumerate(counts))
    return total


if __name__ == "__main__":
    print(solve())
