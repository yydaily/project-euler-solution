def solve(rank):
    length = 19
    words = tuple(str(11**k) for k in range(1, 19))
    prefixes = sorted({s[:i] for s in words for i in range(len(s))}, key=len)
    transitions = []
    for prefix in prefixes:
        row = []
        for digit in "0123456789":
            s = prefix + digit
            if s.endswith(words):
                row.append(-1)
            else:
                row.append(max(i for i, t in enumerate(prefixes) if s.endswith(t)))
        transitions.append(row)

    ways = [[1] * len(prefixes)]
    for _ in range(length):
        ways.append([sum(ways[-1][j] for j in row if j >= 0) for row in transitions])

    rank += 1  # Include zero among the padded strings.
    state = answer = 0
    for left in reversed(range(length)):
        for digit, dest in enumerate(transitions[state]):
            if dest < 0:
                continue
            if rank > ways[left][dest]:
                rank -= ways[left][dest]
            else:
                state = dest
                answer = answer*10 + digit
                break
    return answer


if __name__ == "__main__":
    print(solve(10**18))
