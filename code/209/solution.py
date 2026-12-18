def main():
    seen = [False] * 64
    answer = 1
    for start in range(64):
        if seen[start]:
            continue
        state = start
        length = 0
        while not seen[state]:
            seen[state] = True
            bit = ((state >> 5) ^ ((state >> 4) & (state >> 3))) & 1
            state = ((state << 1) & 63) | bit
            length += 1
        # 长为 n 的环有 Lucas(n) 种不含相邻两个 1 的标记。
        previous = 2
        current = 1
        for i in range(1, length):
            previous, current = current, previous + current
        answer *= current
    print(answer)


if __name__ == "__main__":
    main()
