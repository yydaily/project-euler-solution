MOD = 123_123_123


def valid(n):
    if n == 1:
        return True
    digits = str(n)
    return set(digits) <= set('123') and all(valid(digits.count(c)) for c in set(digits))


def solve(rank):
    allowed = [True]
    choose = [[1]]
    used = [0, 0, 0]

    def count():
        a, b, c = used
        n = length-a-b-c
        total = 0
        for i in range(n+1):
            if not allowed[a+i]:
                continue
            for j in range(n-i+1):
                if allowed[b+j] and allowed[c+n-i-j]:
                    total += choose[n][i]*choose[n-i][j]
        return total

    length = 0
    while True:
        length += 1
        allowed.append(valid(length))
        prev = choose[-1]
        choose.append([1]+[prev[i-1]+prev[i] for i in range(1, length)]+[1])
        size = count()
        if rank <= size:
            break
        rank -= size

    ans = 0
    for _ in range(length):
        for digit in range(3):
            used[digit] += 1
            size = count()
            if rank <= size:
                ans = (10*ans+digit+1) % MOD
                break
            rank -= size
            used[digit] -= 1
    return ans


if __name__ == "__main__":
    print(solve(111111111111222333))
