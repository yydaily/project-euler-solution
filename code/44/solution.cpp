#include <cmath>
#include <iostream>

long long pentagonal(long long n) {
    return n * (3 * n - 1) / 2;
}

bool is_pentagonal(long long value) {
    long long discriminant = 24 * value + 1;
    long long root = static_cast<long long>(std::sqrt(discriminant));
    return root * root == discriminant && root % 6 == 5;
}

int main() {
    // Search differences in increasing order, so the first match is minimal.
    for (long long n = 1;; ++n) {
        long long difference = pentagonal(n);
        // For gap = k - j, P(n) = P(k) - P(j) = P(gap) + 3 * gap * j.
        // Thus gap < n and gap = n (mod 3), since P(i) = i (mod 3).
        for (long long gap = n - 3; gap > 0; gap -= 3) {
            long long remaining = difference - pentagonal(gap);
            if (remaining % (3 * gap) != 0)
                continue;

            long long j = remaining / (3 * gap);
            if (is_pentagonal(2 * pentagonal(j) + difference)) {
                std::cout << difference << '\n';
                return 0;
            }
        }
    }
}
