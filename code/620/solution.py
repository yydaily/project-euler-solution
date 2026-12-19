from math import acos, pi


def solve(n):
    total = 0
    for s in range(5, n-10):
        for p in range(5, (n-s-1)//2+1):
            b = s+p
            for q in range(p+1, n-s-p+1):
                a = s+q
                d = p+q-2*pi
                delta = a*a-b*b
                alpha = acos((delta+d*d)/(2*a*d))
                gamma = acos((delta-d*d)/(2*b*d))
                total += int((a*alpha+b*gamma)/pi)
    return total


if __name__ == "__main__":
    print(solve(500))
