#include <algorithm>
#include <cmath>
#include <iostream>
#include <stdexcept>
#include <vector>

int scale(int p) {
    int factor = 10;
    while (factor <= p)
        factor *= 10;
    return factor;
}

std::vector<int> sieve(int limit) {
    std::vector<bool> composite(limit + 1);
    for (int p = 2; p * p <= limit; ++p)
        if (!composite[p])
            for (int m = p * p; m <= limit; m += p)
                composite[m] = true;

    std::vector<int> primes;
    for (int p = 2; p <= limit; ++p)
        if (!composite[p])
            primes.push_back(p);
    return primes;
}

int minimumSum(int size, int bound) {
    // Every member is below bound. Cover the square root of every concatenation.
    auto primes = sieve(static_cast<int>(std::sqrt(1LL * bound * scale(bound - 1))));
    std::vector<int> candidates, factors(bound);
    for (int p : primes) {
        if (p < bound && p != 2 && p != 5) {
            candidates.push_back(p);
            factors[p] = scale(p);
        }
    }

    auto compatible = [&](int a, int b) {
        if ((a + b) % 3 == 0)
            return false;
        long long ab = 1LL * a * factors[b] + b;
        long long ba = 1LL * b * factors[a] + a;
        // Both have the same digit count, so each exceeds sqrt(max(ab, ba)).
        // At bound 30000 each is below 3e9 and their product fits in 64 bits.
        long long product = ab * ba;
        for (int p : primes) {
            if (1LL * p * p > std::max(ab, ba))
                break;
            if (product % p == 0)
                return false;
        }
        return true;
    };

    int best = bound;
    auto search = [&](auto& self, const std::vector<int>& options, int need, int total) -> void {
        int n = static_cast<int>(options.size());
        if (n < need)
            return;
        if (need == 1) {
            best = std::min(best, total + options.front());
            return;
        }

        for (int i = 0; i <= n - need; ++i) {
            int p = options[i];
            if (total + need * p >= best)
                break;
            // Any later q needs room for p and another need - 2 primes above p.
            int cutoff = best - total - (need - 1) * p;
            std::vector<int> remaining;
            for (int j = i + 1; j < n && options[j] < cutoff; ++j)
                if (compatible(p, options[j]))
                    remaining.push_back(options[j]);
            self(self, remaining, need - 1, total + p);
        }
    };
    search(search, candidates, size, 0);
    if (best == bound)
        throw std::runtime_error("No set found below the sum bound");
    return best;
}

int main() {
    std::cout << minimumSum(5, 30'000) << '\n';
}
