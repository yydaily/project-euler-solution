#include <iostream>

// x is odd and at least 17.
long long smallestFactor(long long x) {
    if (x % 3 == 0) return 3;
    for (long long p = 5; p * p <= x; p += 6) {
        if (x % p == 0) return p;
        if (x % (p + 2) == 0) return p + 2;
    }
    return x;
}

long long solve(long long limit) {
    if (limit < 6) return limit + 9;
    if (limit < 9) return limit + 10;
    long long n = 9;
    // At every jump g(n) = 3*n.
    while (n < limit) {
        long long step = (smallestFactor(2 * n - 1) - 1) / 2;
        if (n + step > limit) break;
        n += step;
    }
    return limit + 2 * n;
}

int main() {
    std::cout << (solve(1000000000000000L)) << '\n';
}
