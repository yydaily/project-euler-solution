#include <iostream>

// Adjacent fractions with denominators b,d have midpoint denominator 2*b*d.
constexpr long long bound = 100000000 / 2;

long long subtree(long long b, long long d) {
    // b < d. Count the entire chain (b, d + k*b) in one step.
    long long total = (bound / b - d) / b + 1;
    while (d * (b + d) <= bound) {
        total += subtree(d, b + d);
        d += b;
    }
    return total;
}

int main() {
    // Pairs (0/1, 1/d) give 1/(2*d), which must be strictly below 1/100.
    long long total = bound - 50;
    for (long long k = 100; k * (k + 1) <= bound; ++k) total += subtree(k, k + 1);
    std::cout << total << '\n';
}
