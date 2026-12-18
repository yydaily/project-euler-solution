def solve(limit):
    # G(i) = v for a run of G(v) successive indices i.
    g = [0, 1, 2]
    i = v = n = target = 1
    position = last = answer = 0
    while n < limit:
        for _ in range(g[v]):
            end = position + i * v
            while n < limit and target <= end:
                answer += last + (target - position + i - 1) // i
                n += 1
                target = n**3
            position = end
            last += v
            i += 1
        v += 1
        if v == len(g):
            g.append(1 + g[v - g[g[-1]]])
    return answer


if __name__ == "__main__":
    print(solve(1000000))
