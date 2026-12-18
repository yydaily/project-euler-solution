from itertools import count


def avoids_zero(n):
    a = b = c = 1
    while True:
        a, b, c = b, c, (a + b + c) % n
        if c == 0:
            return False
        # Equal residues restart the same sequence scaled by a unit modulo n.
        if a == b == c:
            return True


def solve(rank):
    bases = []
    for n in count(3, 2):
        if not any(n % d == 0 for d in bases):
            if not avoids_zero(n):
                continue
            bases.append(n)
        rank -= 1
        if rank == 0:
            return n


if __name__ == "__main__":
    print(solve(124))
