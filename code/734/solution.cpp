#include <iostream>
#include <vector>

int solve(int n, int k) {
    if (n < 3) return n == 2 ? 1 : 0;
    const int mod = 1000000007;
    int length = (n + 1) / 2, size = 1;
    while (size < length) size *= 2;
    std::vector<bool> composite(length);
    std::vector<int> f(size);
    for (int p = 3; p * p <= n; p += 2)
        if (!composite[p / 2])
            for (int i = p * p / 2; i < length; i += p) composite[i] = true;
    for (int i = 1; i < length; ++i)
        if (!composite[i]) f[i] = 1;
    ++f[1];  // 2 and 3 both map to 1
    for (int bit = 1; bit < size; bit *= 2)
        for (int i = 0; i < size; ++i)
            if ((i & bit) != 0) f[i] += f[i - bit];

    std::vector<int> powers(f[size - 1] + 1);
    for (int i = 1; i <= f[size - 1]; ++i) {
        long long x = i, y = 1;
        for (int e = k; e > 0; e >>= 1) {
            if ((e & 1) != 0) y = y * x % mod;
            x = x * x % mod;
        }
        powers[i] = (int) y;
    }
    for (int i = 0; i < size; ++i) f[i] = powers[f[i]];
    for (int bit = 1; bit < size; bit *= 2)
        for (int i = 0; i < size; ++i)
            if ((i & bit) != 0) {
                f[i] -= f[i - bit];
                if (f[i] < 0) f[i] += mod;
            }
    long long total = 0;
    for (int i = 1; i < length; ++i)
        if (!composite[i]) total += f[i];
    return (int) (total % mod);
}

int main() {
    std::cout << solve(1000000, 999983) << '\n';
}
