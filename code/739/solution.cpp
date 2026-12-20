#include <iostream>
#include <vector>

long long solve(int n) {
    if (n == 1) return 1;
    const long long mod = 1000000007;
    long long prev = 1, cur = 3, cat = 1, fact = 1;
    for (long long i = 2; i < n; ++i) {
        long long nextCat = (4 * i - 6) * cat % mod;
        long long value = (4 * cur + (i - 1) * prev - 2 * cat + 2 * mod) % mod;
        prev = cur;
        cur = (i * value - 4 * nextCat + 4 * mod) % mod;
        cat = nextCat;
        fact = fact * i % mod;
    }
    // Unscale by (n-1)! with a single modular inverse.
    for (long long e = mod - 2; e > 0; e >>= 1) {
        if ((e & 1) != 0) cur = cur * fact % mod;
        fact = fact * fact % mod;
    }
    return cur;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
