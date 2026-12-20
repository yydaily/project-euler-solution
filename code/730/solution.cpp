#include <iostream>
#include <vector>
#include <algorithm>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long descendants(long long p, long long q, long long r, long long limit) {
    long long count = 0;
    while (true) {
        ++count;
        long long gap = q - p;
        if (7 * r - 5 * gap > limit) return count;
        if (7 * r + 5 * gap <= limit) {
            if (gap != 0) {
                long long step = 2 * (r + gap);
                count += descendants(step - q, step + p, step + r, limit);
            }
            if (7 * r + 5 * (p + q) <= limit) {
                long long step = 2 * (r + p + q);
                count += descendants(step - q, step - p, step + r, limit);
            }
        }
        // Continue along the cheapest branch without growing the stack.
        long long step = 2 * (r - gap);
        p = step - p;
        q += step;
        r += step;
    }
}

long long solve(int m, long long limit) {
    long long total = 0;
    for (int q = 0; q <= std::max(1, m / 2); ++q) {
        for (int p = 0; p <= q; ++p) {
            for (int r = std::max(1, p + q); r * r <= p * p + q * q + m; ++r) {
                if (p + q + r > limit || gcd(gcd(p, q), r) != 1) continue;
                if (p > 0) ++total;
                for (int i = 0; i < (p == 0 ? 1 : 2); ++i) {
                    for (int j = 0; j < (q == 0 ? 1 : 2); ++j) {
                        int x = i == 0 ? p : -p, y = j == 0 ? q : -q;
                        if (p == q && x > y) continue;
                        int step = 2 * (r - x - y);
                        if (step > 0 && x + y + r + 3 * step <= limit)
                            total += descendants(step + std::min(x, y),
                                                 step + std::max(x, y), step + r, limit);
                    }
                }
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(100, 100000000) << '\n';
}
