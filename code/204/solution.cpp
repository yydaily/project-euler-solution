#include <iostream>
#include <iterator>

constexpr int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
                          43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97};

int count(int i, int limit) {
    if (limit <= primes[i]) return limit;
    if (i == 0) {
        int powers = 0;
        for (; limit > 0; limit /= 2) ++powers;
        return powers;
    }
    // Split according to divisibility by the largest allowed prime.
    return count(i - 1, limit) + count(i, limit / primes[i]);
}

int main() {
    std::cout << count(std::size(primes) - 1, 1'000'000'000) << '\n';
}
