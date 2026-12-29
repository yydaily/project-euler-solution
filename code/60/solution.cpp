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

// A failed Fermat test proves compositeness. Passing is only a filter.
bool passesFermat(long long n) {
    long long power = 2, value = 1;
    for (long long k = n - 1; k > 0; k /= 2) {
        if (k % 2)
            value = value * power % n;
        power = power * power % n;
    }
    return value == 1;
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

    auto passes = [&](int a, int b, bool exact) {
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
            if (!exact && p > 47)
                return passesFermat(ab) && passesFermat(ba);
            if (product % p == 0)
                return false;
        }
        return true;
    };

    std::vector<int> selected;
    auto verify = [&](int last) {
        for (std::size_t i = 0; i < selected.size(); ++i) {
            if (!passes(selected[i], last, true))
                return false;
            for (std::size_t j = 0; j < i; ++j)
                if (!passes(selected[j], selected[i], true))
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
            for (int p : options) {
                if (total + p >= best)
                    break;
                if (verify(p)) {
                    best = total + p;
                    break;
                }
            }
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
                if (passes(p, options[j], false))
                    remaining.push_back(options[j]);
            selected.push_back(p);
            self(self, remaining, need - 1, total + p);
            selected.pop_back();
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
