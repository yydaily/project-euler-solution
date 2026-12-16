def count_expansions():
    p = q = 1
    threshold = 10
    count = 0
    for _ in range(1000):
        # 1 + 1/(1 + p/q) = (p + 2q)/(p + q). This preserves coprimality.
        next_q = p + q
        p, q = next_q + q, next_q

        # Keep the smallest power of ten strictly above the denominator.
        while q >= threshold:
            threshold *= 10
        if p >= threshold:
            count += 1
    return count


if __name__ == "__main__":
    print(count_expansions())
