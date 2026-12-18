#include <iostream>
#include <utility>
#include <vector>

std::vector<int> primes_one_mod_four(int bound) {
    std::vector<bool> composite(bound + 1);
    for (int p = 2; p * p <= bound; ++p) {
        if (composite[p]) continue;
        for (int i = p * p; i <= bound; i += p) composite[i] = true;
    }
    std::vector<int> primes;
    for (int i = 5; i <= bound; i += 4) {
        if (!composite[i]) primes.push_back(i);
    }
    return primes;
}

long long multiply_power(long long base, int p, int exponent, long long limit) {
    for (int i = 0; i < exponent; ++i) {
        if (base > limit / p) return limit + 1;
        base *= p;
    }
    return base;
}

long long solve(long long limit) {
    // The smallest core is 5^3 * 13^2 * 17.
    auto primes = primes_one_mod_four(limit / (125 * 169));
    int bound = limit / (125 * 169 * 17);
    std::vector<bool> allowed(bound + 1, true);
    for (int p : primes) {
        if (p > bound) break;
        for (int i = p; i <= bound; i += p) allowed[i] = false;
    }
    std::vector<long long> prefix(bound + 1);
    for (int i = 1; i <= bound; ++i) prefix[i] = prefix[i - 1] + (allowed[i] ? i : 0);

    long long total = 0;
    for (auto [a, b] : {std::pair{10, 2}, std::pair{7, 3}, std::pair{3, 2}}) {
        for (int p : primes) {
            long long power = multiply_power(1, p, a, limit);
            if (power > limit) break;
            for (int q : primes) {
                long long base = multiply_power(power, q, b, limit);
                if (base > limit) break;
                if (p == q) continue;
                if (a != 3) {
                    total += base * prefix[limit / base];
                    continue;
                }
                // Only the (3, 2, 1) pattern needs a third prime.
                for (int r : primes) {
                    long long core = base * r;
                    if (core > limit) break;
                    if (r != p && r != q) total += core * prefix[limit / core];
                }
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(100'000'000'000LL) << '\n';
}
