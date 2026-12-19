def sequence(n):
    r = 6563116
    for _ in range(n):
        yield r
        r = r*r % 32745673


def distance(length, n, j):
    west = sum(r > 10**7 for r in sequence(n))
    backwards = j <= west
    rank = west-j+1 if backwards else j-west
    x = 0
    for r in sequence(n):
        x += r % 1000 + 1
        if (r > 10**7) == backwards:
            rank -= 1
            if rank == 0:
                return length-20*j+10 + (x if backwards else -x)


if __name__ == "__main__":
    print(distance(10**9, 1000001, 500001))
