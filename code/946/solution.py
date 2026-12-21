def solve(target):
    a, b, c, d = 2, 3, 3, 2
    count = total = 0
    primes = []
    p = 2
    while True:
        is_prime = True
        for q in primes:
            if q*q > p:
                break
            if p % q == 0:
                is_prime = False
                break
        if is_prime:
            primes.append(p)
            a, b, c, d = 2*a+b, a, 2*c+d, c
            seen = {}
            left = p
            while True:
                while c*(c+d) > 0 and a//c == (a+b)//(c+d):
                    v = a//c
                    total += v
                    count += 1
                    if count == target:
                        return total
                    a, b, c, d = c, d, a-v*c, b-v*d
                if not left:
                    break
                state = a, b, c, d
                if state in seen:
                    old, k, s = seen[state]
                    steps, output = old-left, count-k
                    copies = min(left//steps, (target-count-1)//output)
                    left -= copies*steps
                    total += copies*(total-s)
                    count += copies*output
                    if not left:
                        break
                else:
                    seen[state] = left, count, total
                a, b, c, d = a+b, a, c+d, c
                left -= 1
        p += 1


if __name__ == "__main__":
    print(solve(100000000))
