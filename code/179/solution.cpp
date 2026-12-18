#include <cstdint>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 10000000;
    std::vector<std::uint16_t> divisors(limit + 1);
    std::vector<std::uint8_t> exponent(limit + 1);
    std::vector<int> primes;
    int total = 0;
    divisors[1] = 1;
    for (int n = 2; n <= limit; ++n) {
        if (!divisors[n]) {
            if (n <= limit / n) primes.push_back(n);
            divisors[n] = 2;
            exponent[n] = 1;
        }
        if (divisors[n] == divisors[n - 1]) ++total;
        for (int p : primes) {
            if (p > limit / n) break;
            int product = n * p;
            if (n % p == 0) {
                // Increase the exponent of the smallest prime factor.
                int e = exponent[n];
                exponent[product] = e + 1;
                divisors[product] = divisors[n] / (e + 1) * (e + 2);
                break;
            }
            exponent[product] = 1;
            divisors[product] = divisors[n] * 2;
        }
    }
    std::cout << total << '\n';
}
