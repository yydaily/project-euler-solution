#include <cmath>
#include <iostream>
#include <unordered_map>

using i64 = long long;
std::unordered_map<int, i64> memo;

// Sum 2a over coprime positive pairs inside the quarter circle.
i64 primitive_weight(int m) {
    if (auto it = memo.find(m); it != memo.end()) return it->second;
    i64 total = 0;
    for (int b = 1; b * b <= m; ++b) {
        int a = std::sqrt(m - b * b);
        total += i64(a) * (a + 1);
    }
    for (int d = 2; 2 * d * d <= m; ++d) {
        total -= d * primitive_weight(m / (d * d));
    }
    return memo[m] = total;
}

// Sum d over all positive pairs (d, k) with d*k <= m.
i64 divisor_sum(int m) {
    i64 root = std::sqrt(m), total = 0;
    for (int i = 1; i <= root; ++i) {
        i64 q = m / i;
        total += i * q + (q * (q + 1) - root * (root + 1)) / 2;
    }
    return total;
}

int main() {
    constexpr int n = 100000000;
    i64 total = divisor_sum(n), previous = 0;
    for (int left = 2, right; left <= n; left = right + 1) {
        int q = n / left;
        right = n / q;
        i64 current = primitive_weight(right);
        total += (current - previous) * divisor_sum(q);
        previous = current;
    }
    std::cout << total << '\n';
}
