#include <algorithm>
#include <iostream>
#include <vector>

int inverse(int a, int mod) {
    int b = mod, x = 1, y = 0;
    while (b != 0) {
        int q = a / b;
        int r = a - q * b, z = x - q * y;
        a = b;
        b = r;
        x = y;
        y = z;
    }
    return a == 1 ? (x + mod) % mod : 0;
}

long long solve(int limit) {
    std::vector<int> best(limit + 1);
    for (int d = 2; d * d <= limit; ++d) {
        int end = limit / d;
        std::vector<int> inv(d);
        for (int r = 1; r < d && r <= end - d; ++r) inv[r] = inverse(r, d);
        for (int m = d + 1; m <= end; ++m) {
            int x = m * inv[m % d];
            if (x == 0) continue;
            int n = d * m;
            best[n] = std::max(best[n], std::max(x, n + 1 - x));
        }
    }
    long long sum = 0;
    for (int n = 2; n <= limit; ++n) sum += std::max(1, best[n]);
    return sum;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
