#include <iostream>
#include <vector>

long long count(const std::vector<long long>& factors, std::size_t i, long long m) {
    // Here 3 does not divide the coordinate sum. Count 0 < x < m with x = -m mod 3.
    if (i == factors.size()) return (m + 1) / 3;
    return count(factors, i + 1, m) - count(factors, i + 1, m / factors[i]);
}

int main() {
    constexpr long long sum = (12017639147LL + 3) / 2;
    long long remaining = sum;
    std::vector<long long> factors;
    for (long long p = 2; p * p <= remaining; ++p) {
        if (remaining % p == 0) {
            factors.push_back(p);
            while (remaining % p == 0) remaining /= p;
        }
    }
    if (remaining > 1) factors.push_back(remaining);
    std::cout << count(factors, 0, sum) << '\n';
}
