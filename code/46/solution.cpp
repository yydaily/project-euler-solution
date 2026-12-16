#include <iostream>

bool isOddPrime(int n) {
    for (int d = 3; d * d <= n; d += 2)
        if (n % d == 0)
            return false;
    return true;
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
