def solve(n):
    mod = 998244353
    inner, square, all_words = [1], [], [1]
    answer = 0
    for k in range(1, n//3+1):
        square.append(sum(a*b for a, b in zip(inner, reversed(inner))) % mod)
        a = sum(x*y for x, y in zip(square, reversed(inner)))
        b = sum(x*y for x, y in zip(square, reversed(all_words)))
        inner.append(9*a % mod)
        all_words.append(10*b % mod)
        answer = (answer+9*b) % mod  # No leading zero.
    return answer


if __name__ == "__main__":
    print(solve(10000))
