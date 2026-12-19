def count(d):
    # Before appending a digit, suffix remainders (including empty) are scaled by 10.
    mask = (1 << d) - 1
    bits = [1 << (10*i % d) for i in range(d)]
    image = [0] * (1 << d)
    multiple = [0] * (1 << d)
    for s in range(1, 1 << d):
        t = s & (s - 1)
        b = bits[(s ^ t).bit_length() - 1]
        image[s] = image[t] | b
        multiple[s] = multiple[t] | (image[t] & b)

    dp = {(1, 0, False): 1}
    for pos in range(d):
        following = {}
        for (seen, twice, hit), ways in dp.items():
            for digit in range(int(pos == 0), 10):
                r = digit % d
                a = ((seen << r) | (seen >> (d - r))) & mask
                b = ((twice << r) | (twice >> (d - r))) & mask
                if b & 1 or (hit and a & 1):
                    continue
                used = hit or (a & 1)
                scaled = image[a]
                repeated = 0 if used else multiple[a] | image[b] | (scaled & 1)
                key = (scaled | 1, repeated, used)
                following[key] = following.get(key, 0) + ways
        dp = following
    return sum(v for (_, _, hit), v in dp.items() if hit)


if __name__ == "__main__":
    print(sum(count(d) for d in range(1, 20)))
