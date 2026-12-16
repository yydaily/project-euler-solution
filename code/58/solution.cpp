#include <iostream>
#include <vector>

// All candidates are odd and at least 3.
bool isOddPrime(long long n, const std::vector<int>& primes) {
    for (int p : primes) {
        if (1LL * p * p > n)
            break;
        if (n % p == 0)
            return false;
    }
    return true;
}

int main() {
    std::vector<int> primes;
    int primeCount = 0;
    for (int side = 3; ; side += 2) {
        // Each non-square corner is below side^2, so earlier odd primes suffice.
        long long square = 1LL * side * side;
        for (int k = 1; k <= 3; ++k) {
            if (isOddPrime(square - k * (side - 1), primes))
                ++primeCount;
        }
        if (10 * primeCount < 2 * side - 1) {
            std::cout << side << '\n';
            return 0;
        }

        // Extend the divisor list for the next layer.
        if (isOddPrime(side, primes))
            primes.push_back(side);
    }
}
