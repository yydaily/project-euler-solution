def solve():
    modulus = 10**8
    value = 1
    for _ in range(1855):
        # The period of powers of 1777 modulo 10^8 divides 10^8.
        following = pow(1777, value, modulus)
        if following == value:
            break
        value = following
    return value


if __name__ == "__main__":
    print(f"{solve():08d}")
