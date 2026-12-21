def solve():
    a, b, answer = 0, 3, 0
    while b <= 10**18:
        answer ^= b
        a, b = b, a ^ (b << 1)
    return answer


if __name__ == "__main__":
    print(solve())
