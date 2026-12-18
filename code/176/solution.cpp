#include <iostream>
#include <vector>

int main() {
    // Each factor 2e + 1 of the divisor count determines one exponent.
    int remaining = 2 * 47547 + 1;
    std::vector<int> exponents;
    for (int factor = 3; factor <= remaining; factor += 2) {
        while (remaining % factor == 0) {
            exponents.push_back((factor - 1) / 2);
            remaining /= factor;
        }
    }

    // Assign the largest exponent to the smallest prime. The leg is twice the base.
    long long leg = 2;
    for (int prime : {2, 3, 5, 7, 11}) {
        for (int i = 0; i < exponents.back(); ++i) leg *= prime;
        exponents.pop_back();
    }
    std::cout << leg << '\n';
}
