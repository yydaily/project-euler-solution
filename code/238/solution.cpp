#include <iostream>
#include <string>
#include <vector>

std::string period() {
    constexpr long long seed = 14025256;
    long long value = seed;
    std::string digits;
    do {
        digits += std::to_string(value);
        value = value * value % 20300713;
    } while (value != seed);
    return digits;
}

long long solve(long long limit) {
    auto digits = period();
    int size = 0;
    for (char c : digits) size += c - '0';

    // Mark prefix sums modulo the digit sum of one period.
    std::vector<bool> endpoint(size);
    int sum = 0;
    for (char c : digits) {
        endpoint[sum % size] = true;
        sum += c - '0';
    }

    long long full = limit / size, tail = limit % size;
    long long total = 0;
    for (int k = 1; k <= size; ++k) {
        int target = k % size;
        for (std::size_t i = 0; i < digits.size(); ++i) {
            if (endpoint[target]) {
                total += (full + (k <= tail)) * (i + 1);
                break;
            }
            target += digits[i] - '0';
            if (target >= size) target -= size;
        }
    }
    return total;
}

int main() {
    std::cout << solve(2'000'000'000'000'000LL) << '\n';
}
