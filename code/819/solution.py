from math import fsum


def solve(n):
    prob = [0.0]*(n+1)
    mean = [0.0]*(n+1)
    prob[1] = 1.0
    for i in range(2, n+1):
        # Distinct parents after i independent draws from n positions.
        for j in range(i, 0, -1):
            prob[j] = (j*prob[j] + (n-j+1)*prob[j-1])/n
        cost = 1 + fsum(prob[j]*mean[j] for j in range(1, i))
        mean[i] = cost/(1-prob[i])
    return mean[n]


if __name__ == "__main__":
    print(f"{solve(1000):.6f}")
