#include <iomanip>
#include <iostream>

int main() {
    // Fix three of the 25 primes. Inclusion-exclusion forbids the other 22.
    double term = (25 * 24 * 23 / 6) / (100.0 * 99 * 98);
    double probability = term;
    for (int j = 0; j < 22; ++j) {
        term *= -(22.0 - j) / ((j + 1) * (97 - j));
        probability += term;
    }
    std::cout << std::fixed << std::setprecision(12) << probability << '\n';
}
