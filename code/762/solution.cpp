#include <iostream>
#include <vector>
#include <iomanip>

int digit(int s, int i) {
    return (s >> (2*(i%4))) & 3;
}

int solve(int n) {
    int cost[256] = {}, dp[4][256] = {};
    std::vector<int> edges[256];
    int size[256] = {};
    for (int s = 0; s < 256; ++s)
        for (int i = 0; i < 4; ++i) cost[s] += digit(s, i);
    for (int s = 1; s < 256; ++s) {
        if (cost[s] >= 4) continue;
        for (int t = 0; t < 256; ++t) {
            if (cost[t] >= 4) continue;
            int i = 0;
            for (; i < 4; ++i) {
                int left = digit(s,i) + digit(s,i+3) - digit(t,i);
                if (left < 0 || left > 1) break;
            }
            if (i == 4) edges[s].push_back(t);
        }
        size[s] = (int)edges[s].size();
    }
    for (int step = 0; step < n; ++step) {
        for (int s = 1; s < 256; ++s) {
            if (size[s] == 0) continue;
            long long total = 0;
            for (int k = 0; k < size[s]; ++k) {
                int t = edges[s][k];
                if (t == 0) total += step == 0 ? 1 : 0;
                else if (step >= cost[t]) total += dp[(step-cost[t])%4][t];
            }
            dp[step%4][s] = (int)(total % 1000000000);
        }
    }
    return dp[(n-1)%4][1];
}

int main() {
    std::cout << solve(100000) << '\n';
}
