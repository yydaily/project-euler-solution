def expected(n):
    # At k=floor(t/2) keep V(k) and its left and right increments.
    value, left, right = 0.0, 0.0, 1.0
    central = 1.0
    for t in range(2, 2*n + 1):
        k = t // 2
        if t % 2 == 0:
            value += right
            left = right
            old_right = right * (k - 1) / k
            central *= (2*k - 1) / (2*k)
            ratio = 2 * central
        else:
            old_right = right
            ratio = 2 * central / (1 + central)
        right = (t - value) * ratio
        # Check both slopes at the junction with the continuation line.
        assert old_right <= right + 1e-10
        assert right <= left * (t - k) / k + 1e-10

    # The first sheep must bleat before any white sheep may be removed.
    return value + (right - left) / 2


if __name__ == "__main__":
    print(f"{expected(10000):.6f}")
