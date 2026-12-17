#include <iostream>
#include <stdexcept>
#include <vector>

int main() {
    constexpr int limit = 250000;
    constexpr long long threshold = 10000000000LL;
    std::vector<bool> composite(limit + 1);
    int n = 0;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p])
            continue;
        ++n;
        // For even n the remainder is 2. For odd n reduce 2n modulo p first.
        if (n % 2 == 1 && (2LL * n % p) * p > threshold) {
            std::cout << n << '\n';
            return 0;
        }
        if (p <= limit / p)
            for (int j = p * p; j <= limit; j += p)
                composite[j] = true;
    }
    throw std::runtime_error("Increase the sieve limit");
}
