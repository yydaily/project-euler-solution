def roman(n):
    symbols = "IVXLCDM"
    text = ""
    for i in (2, 1, 0):
        digit = n // 10**i % 10
        one, five, ten = symbols[2*i:2*i+3]
        if digit == 9:
            text += one + ten
        elif digit == 4:
            text += one + five
        else:
            text += five*(digit//5) + one*(digit%5)
    return text


def solve():
    values = {roman(n): n for n in range(1000)}
    expect = {}
    for s in sorted(values, key=len, reverse=True):
        children = [expect[s+c] for c in "IVXLCDM" if s+c in expect]
        expect[s] = (values[s] + 7*sum(children))/(1 + 7*len(children))
    return expect[""] + 1000*7/43


if __name__ == "__main__":
    print(f"{solve():.8f}")
