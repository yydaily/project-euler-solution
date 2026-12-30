#include <cmath>
#include <cstdint>
#include <iostream>

long long denominator(int n, int root) {
    constexpr long long limit = 1000000000000LL;
    // The current continued fraction tail is (sqrt(n) + m) / d.
    int m = 0, d = 1, a = root;
    long long previous = 1, q = 0;
    while (a * q + previous <= limit) {
        long long next = a * q + previous;
        previous = q;
        q = next;
        m = d * a - m;
        d = (n - m * m) / d;
        a = (root + m) / d;
    }

    // Compare the convergent with the last admissible intermediate fraction.
    long long t = (limit - previous) / q;
    // The tail is strictly between a and a + 1, and previous / q <= 1.
    if (2 * t < a) return q;
    if (2 * t > a) return t * q + previous;
    long long bound = (2 * t * d - m) * q + d * previous;
    if (bound > 0 && __int128_t(bound) * bound > __int128_t(n) * q * q) {
        return t * q + previous;
    }
    return q;
}

int main() {
    long long sum = 0;
    for (int n = 2; n <= 100000; ++n) {
        int root = static_cast<int>(std::sqrt(n));
        if (root * root != n) sum += denominator(n, root);
    }
    std::cout << sum << '\n';
}
