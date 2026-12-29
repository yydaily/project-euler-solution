#include <cmath>
#include <iostream>
#include <vector>

long long pentagonal(long long n) {
    return n * (3 * n - 1) / 2;
}

bool is_pentagonal(long long value) {
    long long discriminant = 24 * value + 1;
    long long root = static_cast<long long>(std::sqrt(discriminant));
    return root * root == discriminant && root % 6 == 5;
}

std::vector<long long> divisors(long long value) {
    std::vector<long long> result;
    for (long long d = 1; d * d <= value; ++d) {
        if (value % d != 0)
            continue;
        result.push_back(d);
        if (d * d != value)
            result.push_back(value / d);
    }
    return result;
}

int main() {
    // The first successful difference is minimal.
    for (long long n = 1;; ++n) {
        long long difference = pentagonal(n);
        // 2P(n) = n(3n-1) = gap * (6j + 3gap - 1).
        // The two factors n and 3n-1 are coprime.
        auto right = divisors(3 * n - 1);
        for (long long a : divisors(n)) {
            for (long long b : right) {
                long long gap = a * b;
                if (gap >= n)
                    continue;
                long long six_j = 2 * difference / gap - 3 * gap + 1;
                if (six_j % 6 != 0)
                    continue;
                if (is_pentagonal(2 * pentagonal(six_j / 6) + difference)) {
                    std::cout << difference << '\n';
                    return 0;
                }
            }
        }
    }
}
