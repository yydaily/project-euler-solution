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

// Each length has its own table, keyed only by displacement.
int key(int x, int y) {
    return (x + HALF) * (HALF + 1) + y;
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

    vector<unordered_map<int, i64>> dp(LIMIT + 1);
    dp[0][key(0, 0)] = 1;
    int degenerate = 1;
    for (auto [dx, dy, cost] : dirs) {
        degenerate += HALF / cost;
        // Extending in increasing length handles all multiples without copying dp.
        for (int len = cost; len <= LIMIT; ++len) {
            int rest = LIMIT - len;
            for (auto [id, ways] : dp[len - cost]) {
                int x = id / (HALF + 1) - HALF + dx;
                int y = id % (HALF + 1) + dy;
                if (x * x + y * y <= rest * rest)
                    dp[len][key(x, y)] += ways;
            }
        }
    }

    // For each displacement, maintain all partners of length at most LIMIT - len.
    unordered_map<int, i64> remaining;
    for (const auto& row : dp)
        for (auto [id, ways] : row) remaining[id] += ways;
    i64 total = -degenerate;
    for (int len = 0; len <= LIMIT; ++len) {
        for (auto [id, ways] : dp[len]) total += ways * remaining[id];
        for (auto [id, ways] : dp[LIMIT - len]) remaining[id] -= ways;
    }
    return total;
}

int main() {
    cout << solve() << '\n';
}
