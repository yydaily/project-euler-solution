#include <iostream>

bool isPrime(int n) {
    for (int d = 2; d * d <= n; ++d)
        if (n % d == 0)
            return false;
    return true;
}

int main() {
    constexpr int limit = 1000000;
    int product = 1;
    // Each new prime p multiplies n/phi(n) by p/(p-1), largest for small p.
    for (int p = 2; p <= limit / product; ++p)
        if (isPrime(p))
            product *= p;
    std::cout << product << '\n';
}
