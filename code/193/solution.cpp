#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr long long n = (1LL << 50) - 1;
    constexpr int cutoff = 1 << 20;
    std::vector<int> prefix(cutoff + 1);
    prefix[1] = 1;
    // Sum of mu over the divisors of any integer > 1 is zero.
    for (int d = 1; d <= cutoff / 2; ++d) {
        if (prefix[d] == 0) continue;
        for (int k = 2 * d; k <= cutoff; k += d) prefix[k] -= prefix[d];
    }

    long long total = 0;
    for (int d = 1; d <= cutoff; ++d) {
        total += prefix[d] * (n / (1LL * d * d));
        prefix[d] += prefix[d - 1];
    }

    // large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
    int last = n / (cutoff + 1) / (cutoff + 1);
    std::vector<long long> large(last + 1);
    for (int i = last; i >= 1; --i) {
        int x = static_cast<int>(std::sqrt(n / i));
        long long value = 1;
        for (int j = 2; j <= x;) {
            int q = x / j, end = x / q;
            long long subtotal = q <= cutoff ? prefix[q] : large[i * j * j];
            value -= (end - j + 1) * subtotal;
            j = end + 1;
        }
        large[i] = value;
        total += value - prefix[cutoff];
    }
    std::cout << total << '\n';
}
