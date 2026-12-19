MOD = 123454321
INV = pow(999999, -1, MOD)


def solve(n):
    digits = (1, 2, 3, 4, 3, 2)
    pos = total = 0
    for i in range(1, min(15, n)+1):
        first, left = 0, i
        while left:
            first = first*10+digits[pos]
            left -= digits[pos]
            pos = (pos+1) % 6
        # The next term in this class appends exactly six digits.
        tail = 0
        for j in range(6):
            tail = tail*10+digits[(pos+j) % 6]
        count = (n-i)//15+1
        shift = tail*INV % MOD
        series = (pow(10**6, count, MOD)-1)*INV % MOD
        total += (first+shift)*series-count*shift
    return total % MOD


if __name__ == "__main__":
    print(solve(10**14))
