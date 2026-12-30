#include <algorithm>
#include <cmath>
#include <iostream>
#include <numeric>
#include <vector>

constexpr int MOD = 1000000007;
std::vector<int> fac, inv;

long long power(long long x, int e) {
    long long result = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) result = result * x % MOD;
        x = x * x % MOD;
    }
    return result;
}

long long ways(int x, int y) {
    return (long long)fac[x + y] * inv[x] % MOD * inv[y] % MOD;
}

struct Point { int x, y; };

long long paths(int n) {
    fac.resize(2 * n + 1);
    inv.resize(n + 1);
    fac[0] = 1;
    for (int i = 1; i <= 2 * n; ++i) fac[i] = (int)((long long)fac[i - 1] * i % MOD);
    inv[n] = (int)power(fac[n], MOD - 2);
    for (int i = n; i > 0; --i) inv[i - 1] = (int)((long long)inv[i] * i % MOD);

    std::vector<Point> points;
    int root = (int)std::sqrt(n);
    for (int m = 2; m * m <= 2 * root; ++m) {
        for (int r = 1 + m % 2; r < m; r += 2) {
            if (std::gcd(m, r) != 1) continue;
            int u = m * m - r * r, v = 2 * m * r;
            for (int k = 1; k * std::max(u, v) <= root; ++k) {
                int a = k * std::min(u, v), b = k * std::max(u, v);
                points.push_back({a * a, b * b});
            }
        }
    }
    std::sort(points.begin(), points.end(), [](Point a, Point b) {
        return a.x != b.x ? a.x < b.x : a.y < b.y;
    });
    std::vector<long long> first(points.size());
    long long answer = ways(n, n);
    for (int i = 0; i < (int)points.size(); ++i) {
        int x = points[i].x, y = points[i].y;
        long long count = ways(x, y);
        for (int j = 0; j < i; ++j) {
            int a = points[j].x, b = points[j].y;
            if (b > y) continue;
            // Both reflections have the same number of remaining steps.
            long long factors = (long long)inv[x - a] * inv[y - b];
            if (b <= x) factors += (long long)inv[x - b] * inv[y - a];
            long long common = first[j] * fac[x + y - a - b] % MOD;
            count -= common * (factors % MOD) % MOD;
        }
        first[i] = (count % MOD + MOD) % MOD;
        answer -= 2 * first[i] * ways(n - x, n - y) % MOD;
    }
    return (answer % MOD + MOD) % MOD;
}

int main() {
    std::cout << paths(10000000) << '\n';
}
