#include <algorithm>
#include <cmath>
#include <iostream>
#include <numeric>
#include <vector>

int main() {
    constexpr int limit = 64'000'000, block = 1 << 18;
    std::vector<int> primes;
    for (int p = 2; p * p < limit; ++p) {
        if (std::none_of(primes.begin(), primes.end(), [p](int q) { return p % q == 0; }))
            primes.push_back(p);
    }

    long long total = 0;
    std::vector<int> remaining(block);
    std::vector<long long> sigma(block);
    for (int low = 1; low < limit; low += block) {
        int size = std::min(block, limit - low);
        std::iota(remaining.begin(), remaining.begin() + size, low);
        std::fill_n(sigma.begin(), size, 1);
        for (int p : primes) {
            if (p * p >= low + size) break;
            for (int i = (p - low % p) % p; i < size; i += p) {
                long long factor = 1;
                do {
                    remaining[i] /= p;
                    factor = factor * p * p + 1;
                } while (remaining[i] % p == 0);
                sigma[i] *= factor;
            }
        }
        for (int i = 0; i < size; ++i) {
            // A remaining prime can only occur to the first power.
            long long q = remaining[i];
            if (q > 1) sigma[i] *= 1 + q * q;
            long long root = std::llround(std::sqrt(sigma[i]));
            if (root * root == sigma[i]) total += low + i;
        }
    }
    std::cout << total << '\n';
}
