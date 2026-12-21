from math import isqrt


def periodic(p):
    size = (p-1)//5
    base = 2
    root = 1
    while root == 1:
        root = pow(base, size, p)
        base += 1
    graph = {}
    z = 1
    for _ in range(5):
        graph[z] = z*pow(1+z, size, p) % p
        z = z*root % p
    live = set(graph)
    for _ in range(5):
        live = {graph[z] for z in live}
    return 1 + len(live)*size


def solve(n):
    composite = bytearray(n+1)
    for i in range(2, isqrt(n)+1):
        if not composite[i]:
            composite[i*i::i] = b'\1'*((n-i*i)//i+1)
    return sum(periodic(p) for p in range(11, n+1, 10) if not composite[p])


if __name__ == "__main__":
    print(solve(100000000))
