def solve(limit):
    # G(i) = v for a run of G(v) successive indices i.
    g = [0, 1, 2]
    i = v = n = target = 1
    position = last = answer = 0
    while n < limit:
        length = g[v]
        end = position + v * length * (2*i + length - 1) // 2
        while n < limit and target <= end:
            offset = target - position - 1
            # Using i for every group length overestimates the skip by at most one.
            skip = offset // (i * v)
            used = v * skip * (2*i + skip - 1) // 2
            if used > offset:
                skip -= 1
                used -= v * (i + skip)
            answer += last + skip*v + 1 + (offset - used) // (i + skip)
            n += 1
            target = n**3
        position = end
        last += v * length
        i += length
        v += 1
        if v == len(g):
            g.append(1 + g[v - g[g[-1]]])
    return answer


if __name__ == "__main__":
    print(solve(1000000))
