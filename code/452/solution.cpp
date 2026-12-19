#include <iostream>
#include <algorithm>

static int limit = 1000000000, size = 0;
long long mod = 1234567891;
static int small[31623];
static int large[31623];
static int primes[31623];
long long weight[30];

long long count(int x, int first) {
    int pi = x <= 31622 ? small[x] : large[limit / x];
    long long total = (long long) limit * (pi - first) % mod;
    for (int j = first; j < size; j++) {
        int p = primes[j];
        if (p * p > x) break;
        int y = x / p;
        for (int e = 1; y >= p; e++, y /= p) {
            // Mixed products starting with p^e, then p^(e+1) alone.
            total += weight[e] * count(y, j + 1) % mod + weight[e + 1];
        }
    }
    return total % mod;
}

int main() {
    int root = 31622;
    for (int i = 1; i <= root; i++) {
        small[i] = i - 1;
        large[i] = limit / i - 1;
    }
    for (int p = 2; p <= root; p++) {
        if (small[p] == small[p - 1]) continue;
        int end = std::min(root, limit / (p * p));
        for (int i = 1; i <= end; i++) {
            int j = i * p;
            large[i] -= (j <= root ? large[j] : small[limit / j]) - size;
        }
        for (int i = root; i >= p * p; i--) small[i] -= small[i / p] - size;
        primes[size++] = p;
    }

    long long inverse[30];
    inverse[1] = weight[0] = 1;
    for (int e = 1; e < 30; e++) {
        if (e > 1) inverse[e] = mod - mod / e * inverse[(int) (mod % e)] % mod;
        weight[e] = weight[e - 1] * (limit + e - 1) % mod * inverse[e] % mod;
    }
    std::cout << ((count(limit, 0) + 1) % mod) << '\n';
}
