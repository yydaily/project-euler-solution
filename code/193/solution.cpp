#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr long long n = (1LL << 50) - 1;
    constexpr int cutoff = 1 << 20;
    // Unvisited entries are 2. Replace mu(d) by M(d) after sieving its multiples.
    std::vector<int> prefix(cutoff + 1, 2), primes;
    prefix[0] = 0;
    prefix[1] = 1;
    long long total = n;
    for (int d = 2; d <= cutoff; ++d) {
        int mu = prefix[d];
        if (mu == 2) {
            primes.push_back(d);
            mu = -1;
        }
        for (int p : primes) {
            long long k = 1LL * d * p;
            if (k > cutoff) break;
            if (d % p == 0) {
                prefix[k] = 0;
                break;
            }
            prefix[k] = -mu;
        }
        if (mu) total += mu * (n / (1LL * d * d));
        prefix[d] = prefix[d - 1] + mu;
    }

    // large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
    int last = n / (cutoff + 1) / (cutoff + 1);
    std::vector<long long> large(last + 1);
    for (int i = last; i >= 1; --i) {
        int x = static_cast<int>(std::sqrt(n / i));
        int r = static_cast<int>(std::sqrt(x));
        // Split d*j <= x at r and remove the overlap of the two strips.
        long long value = 1 - x + 1LL * r * prefix[r];
        for (int j = 2; j <= r; ++j) {
            int q = x / j;
            long long subtotal = q <= cutoff ? prefix[q] : large[i * j * j];
            value -= subtotal + q * (prefix[j] - prefix[j - 1]);
        }
        large[i] = value;
        total += value - prefix[cutoff];
    }
    std::cout << total << '\n';
}
