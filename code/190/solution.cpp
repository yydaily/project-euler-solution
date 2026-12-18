#include <iostream>
#include <vector>

// Store a nonnegative integer in base 10^9, least significant block first.
using Integer = std::vector<long long>;
constexpr long long base = 1000000000;

void multiply(Integer& value, int factor) {
    long long carry = 0;
    for (auto& block : value) {
        long long product = block * factor + carry;
        block = product % base;
        carry = product / base;
    }
    if (carry) value.push_back(carry);
}

void divide(Integer& value, int divisor) {
    long long remainder = 0;
    for (auto it = value.rbegin(); it != value.rend(); ++it) {
        long long current = remainder * base + *it;
        *it = current / divisor;
        remainder = current % divisor;
    }
    while (value.size() > 1 && value.back() == 0) value.pop_back();
}

int main() {
    Integer numerator{1};
    long long total = 0;
    for (int m = 1; m <= 15; ++m) {
        // At the maximum x_i = 2*i/(m+1). Reuse the numerator for the next m.
        for (int i = 0; i < m; ++i) multiply(numerator, 2 * m);
        if (m == 1) continue;
        Integer term = numerator;
        for (int i = 0; i < m * (m + 1) / 2; ++i) divide(term, m + 1);
        long long value = 0;
        for (auto it = term.rbegin(); it != term.rend(); ++it) value = value * base + *it;
        total += value;
    }
    std::cout << total << '\n';
}
