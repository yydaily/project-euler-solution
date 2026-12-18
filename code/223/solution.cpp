#include <cmath>
#include <iostream>

constexpr long long limit = 25'000'000;

long long count(long long w, long long x, long long y) {
    // Sides are w+x, w+y, w+x+y, with 0 <= x <= y.
    long long total = 0;
    while (true) {
        long long p = 3 * w + 2 * (x + y);
        if (p > limit) return total;
        ++total;
        if (p + 4 * w + 10 * x > limit) return total;
        if (p + 4 * w + 10 * y > limit) {
            // Only the first branch can fit. Solve 4*x*k^2 + b*k <= remaining.
            long long remaining = limit - p, b = 4 * w + 6 * x;
            if (x == 0) return total + remaining / b;
            long long d = b * b + 16 * x * remaining;
            long long s = std::sqrt(d);
            while (s * s > d) --s;
            while ((s + 1) * (s + 1) <= d) ++s;
            return total + (s - b) / (8 * x);
        }
        if (x != y) total += count(w + 2 * y, y, x + 2 * (w + y));
        if (6 * p - w <= limit) total += count(p, p - w - y, p - w - x);
        // Avoid recursion along the potentially long first branch.
        y += 2 * (w + x);
        w += 2 * x;
    }
}

int main() {
    std::cout << count(1, 0, 0) + count(1, 0, 1) << '\n';
}
