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

    if d % 2 and d % 5:
        # For k distinct residues, process prefixes of lengths k-1 then k.
        layers = [[] for _ in range(d + 1)]
        for s in range(1, mask + 1, 2):
            layers[bin(s).count('1')].append(s)
        clean = [0] * (1 << (d - 1))
        used = [0] * (1 << (d - 1))
        clean[0] = 1
        for k in range(1, d + 1):
            for hit, counts in enumerate((clean, used)):
                for s in layers[k]:
                    ways = counts[s >> 1]
                    if not ways:
                        continue
                    for digit in range(int(k == 1 or hit), 10):
                        r = digit % d
                        a = ((s << r) | (s >> (d - r))) & mask
                        if a & 1:
                            if not hit:
                                used[image[a] >> 1] += ways
                        else:
                            counts[image[a] >> 1] += ways
        return used[-1]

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
