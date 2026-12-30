#include <iostream>
#include <vector>
#include <cmath>
#include <algorithm>
#include <array>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


int solve(int n) {
    int m = n / 4, upper = 0;
    for (int i = 1; i <= m; ++i) upper += 2 * (2 * i - 1) * i;
    int bound = (int) std::sqrt(upper / 2);
    std::vector<std::array<int, 2>> vectors;
    for (int x = 1; x <= m && x * (x + 1) / 2 <= bound; ++x) {
        int count = 0;
        for (int y = 1; y <= m; ++y) {
            for (int j = 1; j <= x; ++j)
                if (gcd(j, y) == 1) ++count;
            if (count > m) break;
            if (gcd(x, y) == 1) vectors.push_back({x, y});
        }
    }
    std::sort(vectors.begin(), vectors.end(), [](auto a, auto b) { return a[1] * b[0] < b[1] * a[0]; });

    for (int axis = 0; axis <= 1; ++axis) {
        int k = m - axis, seen = 0;
        std::vector<std::vector<int>> dp(k + 1, std::vector<int>(bound + 1, upper));

        dp[0][0] = axis;
        // minWidth uses the processed prefix. minHeight uses the suffix.
        std::vector<int> minWidth(k+1, bound+1), minHeight(k+1), freq(m+1);
        minWidth[0] = 0;
        for (const auto& v : vectors) ++freq[v[1]];
        for (const auto& v : vectors) {
            int x = v[0], y = v[1];
            ++seen;
            --freq[y];
            int available = 0;
            for (int h = 1; h <= m && available < k; ++h) {
                for (int i = 0; i < freq[h] && available < k; ++i) {
                    ++available;
                    minHeight[available] = minHeight[available-1] + h;
                }
            }
            for (int j = std::min(k, seen); j >= std::max(1, k-available); --j) {
                int low = minWidth[j-1] + x;
                minWidth[j] = std::min(minWidth[j], low);
                int r = k-j, high = bound-r;
                if (r > 0) high = std::min(high, (upper/(2*minHeight[r])-r)/2);
                for (int w = low; w <= high; ++w) {
                    int cost = dp[j - 1][w - x] + 2 * ((2 * w - x + axis) * y + axis * x);
                    if (cost < dp[j][w]) dp[j][w] = cost;
                }
            }
        }
        for (int value : dp[k]) upper = std::min(upper, value);
    }
    return upper;
}

int main() {
    std::cout << solve(1000) << '\n';
}
