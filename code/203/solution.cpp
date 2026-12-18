#include <algorithm>
#include <iostream>
#include <iterator>
#include <set>

int main() {
    // All prime factors of C(n, k) divide n!, with n <= 50.
    constexpr int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47};
    std::set<long long> values;
    for (int n = 0; n <= 50; ++n) {
        long long value = 1;
        values.insert(value);
        for (int k = 1; k <= n / 2; ++k) {
            value = value * (n - k + 1) / k;
            values.insert(value);
        }
    }
    long long sum = 0;
    for (long long v : values) {
        if (std::none_of(std::begin(primes), std::end(primes),
                         [v](int p) { return v % (p * p) == 0; }))
            sum += v;
    }
    std::cout << sum << '\n';
}
