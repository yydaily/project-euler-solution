#include <cmath>
#include <iostream>
#include <vector>

long long triangle(long long x) {
    x %= 2000000000;
    return x * (x + 1) / 2 % 1000000000;
}

int main() {
    long long n = 100000000000L, mod = 1000000000;
    int limit = 2000000;
    std::vector<int> small(limit + 1, 1);
    std::vector<bool> prime(limit + 1);
    small[0] = 0;
    // Ascending order includes every power of p in the divisor sum.
    for (int p = 2; p <= limit; p++) {
        if (small[p] != 1) continue;
        prime[p] = true;
        for (int k = 1; k <= limit / p; k++) small[p * k] += p * small[k];
    }
    long long t = 0, previous = 0;
    for (int j = 1; j <= limit; j++) {
        t = (t + small[j]) % mod;
        long long square = t * t % mod;
        small[j] = (int) ((square - previous + mod) % mod);
        previous = square;
    }

    // Invert the divisor sum in descending order for each prime.
    for (int p = 2; p <= limit; p++) {
        if (!prime[p]) continue;
        for (int k = limit / p; k > 0; k--) {
            small[p * k] = (int) ((small[p * k] + mod - (long long) p * small[k] % mod) % mod);
        }
    }
    for (int j = 1; j <= limit; j++) small[j] = (int) ((small[j] + small[j - 1]) % mod);

    int last = (int) (n / (limit + 1));
    std::vector<int> large(last + 1);
    for (int i = last; i > 0; i--) {
        long long x = n / i, root = (long long) std::sqrt(x);
        long long tailBase = triangle(root), subtract = 0;
        t = 0;
        for (int d = 1; d <= root; d++) {
            long long q = x / d;
            long long tail = triangle(q) - tailBase;
            t += d * q + tail;
            subtract += tail * (small[d] - small[d - 1]) % mod;
            if (d > 1) {
                long long sub = q <= limit ? small[(int) q] : large[i * d];
                subtract += d * sub % mod;
            }
        }
        t %= mod;
        large[i] = (int) (((t * t - subtract) % mod + mod) % mod);
    }
    std::cout << (large[1]) << '\n';
}
