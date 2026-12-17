#include <array>
#include <iostream>
#include <vector>

constexpr int full = (1 << 9) - 1;
using Counts = std::array<int, full + 1>;

std::vector<int> primes_up_to(int limit) {
    std::vector<bool> composite(limit + 1);
    std::vector<int> primes;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p])
            continue;
        primes.push_back(p);
        for (int i = p * p; i <= limit; i += p)
            composite[i] = true;
    }
    return primes;
}

// All nine digits sum to 45, so every possible prime has at most eight digits.
const auto primes = primes_up_to(10000);

bool is_prime(int n) {
    if (n < 10)
        return n == 2 || n == 3 || n == 5 || n == 7;
    if (n % 2 == 0 || n % 5 == 0 || n % 3 == 0)
        return false;
    for (int p : primes) {
        if (p * p > n)
            break;
        if (n % p == 0)
            return false;
    }
    return true;
}

void visit(int value, int used, Counts& counts) {
    if (is_prime(value))
        ++counts[used];
    if (value >= 10'000'000)
        return;
    for (int digit = 1; digit <= 9; ++digit) {
        int bit = 1 << (digit - 1);
        if (!(used & bit))
            visit(value * 10 + digit, used | bit, counts);
    }
}

int main() {
    Counts counts{}, ways{};
    visit(0, 0, counts);
    ways[0] = 1;
    for (int mask = 1; mask <= full; ++mask) {
        // Only one prime in the set contains the smallest remaining digit.
        int first = mask & -mask;
        for (int part = mask; part; part = (part - 1) & mask)
            if (part & first)
                ways[mask] += counts[part] * ways[mask ^ part];
    }
    std::cout << ways[full] << '\n';
}
