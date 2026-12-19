#include <iostream>
#include <vector>
#include <cmath>
#include <utility>

int offset(int i) {
    return i*(i+1)/2;
}

int solve(int n, int target) {
    std::vector<std::pair<int,int>> moves;
    std::vector<int> vertical;
    int a = 1, b = 2;
    while (a*a <= 2*n*n) {
        if (a <= n) vertical.push_back(a);
        for (int x = 1; x <= a && x <= n; ++x) {
            int y = (int)std::sqrt(a*a-x*x);
            if (y <= n && x*x+y*y == a*a)
                moves.emplace_back(x, y);
        }
        int next = a+b;
        a = b;
        b = next;
    }

    std::vector<int> dp(offset(n+1));
    std::vector<long long> row(n+1);
    for (int i = 0; i <= n; ++i) {
        for (int j = 0; j <= i; ++j) row[j] = 0;
        if (i == 0) row[0] = 1;
        for (auto [dx,dy] : moves) {

            if (dx > i || dy > i) continue;
            int x = i-dx, start = offset(x);
            int end = x < i-dy ? x : i-dy;
            for (int y = 0; y <= end; ++y) row[y+dy] += dp[start+y];
            for (int y = end+1; y <= i-dy && y < i; ++y)
                row[y+dy] += dp[offset(y)+x];
        }
        int start = offset(i);
        for (int j = 0; j <= i; ++j) {
            long long value = row[j];
            // On the diagonal the reflected horizontal step also uses this row.
            for (int step : vertical) {
                if (step > j) break;
                value += (i == j ? 2 : 1)*dp[start+j-step];
            }
            dp[start+j] = (int)(value%1000000007);
        }
    }
    return dp[offset(n)+target];
}

int main() {
    std::cout << solve(10000, 10000) << '\n';
}
