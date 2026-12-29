#include <iostream>
#include <vector>

bool isOddPrime(int n) {
    // Only odd numbers >= 3 are queried. Index i represents 2*i + 1.
    static std::vector<bool> composite;
    if (n / 2 >= static_cast<int>(composite.size())) {
        composite.assign(n, false);  // Sieve odd numbers below 2*n.
        for (int p = 3; p * p < 2 * n; p += 2) {
            if (composite[p / 2])
                continue;
            for (int i = p * p / 2; i < n; i += p)
                composite[i] = true;
        }
    }
    return !composite[n / 2];
}

bool isCounterexample(int n) {
    // k = 0 rules out primes. All remainders are odd and at least 3.
    for (int k = 0; 2 * k * k <= n - 3; ++k)
        if (isOddPrime(n - 2 * k * k))
            return false;
    return true;
}

int main() {
    for (int n = 9; ; n += 2) {
        if (isCounterexample(n)) {
            std::cout << n << '\n';
            return 0;
        }
    }
}
