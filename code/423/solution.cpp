#include <iostream>
#include <vector>

int main() {
    int limit = 50000000, mod = 1000000007;
    std::vector<bool> composite(limit + 1);
    for (int i = 2; i * i <= limit; i++)
        if (!composite[i])
            for (int j = i * i; j <= limit; j += i) composite[j] = true;
    std::vector<int> inv(limit);
    inv[1] = 1;
    int k = 0, r = 0;
    long long count = 6, boundary = 6, total = 6;
    for (int i = 1; i < limit; i++) {
        if (i > 1) inv[i] = mod - (int) ((long long) (mod / i) * inv[mod % i] % mod);
        // boundary counts sequences of length i with exactly k equal pairs.
        if (!composite[i + 1]) {
            k++;
            long long scaled = boundary * inv[k] % mod;
            count = (6 * count + scaled * r) % mod;
            boundary = scaled * i % mod;
        } else {
            r++;
            count = (6 * count - boundary + mod) % mod;
            boundary = boundary * (5 * i) % mod * inv[r] % mod;
        }
        total += count;
    }
    std::cout << (total % mod) << '\n';
}
