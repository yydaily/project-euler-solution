MOD = 1_000_000_007


def solve(p):
    a, b, c = 17**p, 19**p, 23**p
    step = b * pow(c, -1, a) % a
    jump = c * pow(b, -1, a) % a
    starts = [0]
    k = 1
    while True:
        i = k * jump % a
        if i * b < k * c:
            break
        starts.append(i)
        k += 1
    starts.sort()
    starts.append(a)

    # Sum 12*a*G over arithmetic runs of first reachable values.
    total = a * (a-1) * (a+1)
    for left, right in zip(starts, starts[1:]):
        m = right-left
        first = a+b+c+(left*step % a)*c
        u = m*(m-1)*b
        total += 6*m*first*(first-a) + 3*u*(2*first-a) + u*(2*m-1)*b
    return total // (12*a) % MOD


if __name__ == "__main__":
    print(solve(6))
