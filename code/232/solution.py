def win_probability(target):
    # Rows are points still needed by Player 1. Player 2 moves next.
    prev = [0.0] * (target + 1)
    row = [0.0] * (target + 1)
    for _ in range(target):
        for b in range(1, target + 1):
            best = 0.0
            gain = 1
            while True:
                # Eliminate the self-loop where neither player scores.
                success = 2.0 if gain >= b else row[b - gain] + prev[b - gain]
                odds = 2 * gain - 1
                best = max(best, (success + odds * prev[b]) / (odds + 2))
                if gain >= b:
                    break
                gain *= 2
            row[b] = best
        prev, row = row, prev
    # Player 1 takes the opening toss.
    return (prev[target] + row[target]) / 2


if __name__ == "__main__":
    print(f"{win_probability(100):.8f}")
