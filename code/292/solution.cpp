#include <iostream>
#include <algorithm>
#include <array>
#include <cmath>
#include <unordered_map>
#include <vector>

using namespace std;
using i64 = long long;

const int LIMIT = 120;
const int HALF = LIMIT / 2;

// Pack displacement and length. The distance bound gives |x|, y <= HALF.
int key(int x, int y, int length) {
    return ((x + HALF) * (HALF + 1) + y) * (LIMIT + 1) + length;
}

int gcd(int a, int b) {
    while (b != 0) {
        int rem = a % b;
        a = b;
        b = rem;
    }
    return a;
}

i64 solve() {
    vector<array<int, 3>> dirs = {{1, 0, 1}, {0, 1, 1}};
    for (int a = 1; a < HALF; ++a) {
        for (int b = 1; b < HALF; ++b) {
            int c = (int) sqrt(a * a + b * b);
            if (c <= HALF && c * c == a * a + b * b && gcd(a, b) == 1) {
                dirs.push_back({a, b, c});
                dirs.push_back({-a, b, c});
            }
        }
    }
    sort(dirs.begin(), dirs.end(), [](auto a, auto b) { return a[2] > b[2]; });

    unordered_map<int, i64> dp;
    dp[key(0, 0, 0)] = 1;
    int degenerate = 1;
    for (auto [dx, dy, cost] : dirs) {
        degenerate += HALF / cost;
        auto next = dp;
        for (auto [id, ways] : dp) {
            int point = id / (LIMIT + 1);
            int x = point / (HALF + 1) - HALF, y = point % (HALF + 1);
            for (int len = id % (LIMIT + 1) + cost; len <= LIMIT; len += cost) {
                x += dx;
                y += dy;
                if (x * x + y * y > (LIMIT - len) * (LIMIT - len))
                    break;
                next[key(x, y, len)] += ways;
            }
        }
        dp.swap(next);
    }

    // The other half, after negation, must have the same displacement.
    i64 total = -degenerate;
    for (auto [id, ways] : dp) {
        int len = id % (LIMIT + 1);
        for (int j = 0; j + len <= LIMIT; ++j) {
            auto it = dp.find(id - len + j);
            if (it != dp.end())
                total += ways * it->second;
        }
    }
    return total;
}

int main() {
    cout << solve() << '\n';
}
