#include <iostream>
#include <vector>

int main() {
    int n = 7500000, mod = 1000000009;
    std::vector<int> fact(n + 1);
    std::vector<int> inv(n + 1);
    std::vector<int> left(n + 1);
    std::vector<int> right(n + 1);
    fact[0] = left[0] = inv[1] = 1;
    for (int i = 1; i <= n; i++) {
        if (i > 1) inv[i] = mod - (int) ((long long) (mod / i) * inv[mod % i] % mod);
        fact[i] = (int) ((long long) fact[i - 1] * i % mod);
        left[i] = (int) ((long long) left[i - 1] * n % mod * inv[i] % mod);
        right[i] = i == 1 ? 1 :
            (int) ((long long) right[i - 1] * (mod + 1 - n) % mod * inv[i] % mod);
    }

    long long total = 0;
    for (int k = 1; k <= n; k++) {
        // m is the number of positions left after j blocks of length k.
        for (int j = 1, m = n - k; m >= 0; j++, m -= k) {
            long long weight = ((long long) (n - 1) * m + (long long) n * j) % mod;
            long long term = (long long) fact[m + j - 1] * left[m] % mod;
            total += term * right[j] % mod * weight % mod;
        }
    }
    std::cout << (total % mod) << '\n';
}
