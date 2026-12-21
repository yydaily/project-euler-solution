from math import comb


def solve(n):
    single = [1]+[0]*n
    pairs = [0]*(n+1)
    for digit in "1234567890":
        for length in range(n, 0, -1):
            slots = length - (digit == "0")
            for add in range(1, slots+1):
                t = comb(slots, add)
                pairs[length] += t*t*pairs[length-add]+comb(t, 2)*single[length-add]
                single[length] += t*single[length-add]
    return pairs[n]


if __name__ == "__main__":
    print(solve(12))
