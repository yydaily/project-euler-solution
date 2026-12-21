def solve():
    mod = 10**15
    tower = 1
    # Height 4 fixes the residue modulo 2**15, then one factor of 5 per level.
    for _ in range(4+15):
        tower = pow(2, tower, mod)
    return (tower-3) % mod


if __name__ == "__main__":
    print(solve())
