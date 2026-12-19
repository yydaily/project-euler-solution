#include <iostream>
#include <vector>
#include <string>

long long solve(int n) {
    if (n < 4) return 0;
    std::string words[] = {"FREE", "FARE", "AREA", "REEF"};
    std::vector<int> hit(256);
    for (int i = 0; i < 4; ++i) {
        int code = 0;
        for (char c : words[i])
            code = 4*code + (int)std::string("AEFR").find(c);
        hit[code] = 1 << i;
    }
    std::vector<std::vector<long long>> dp(64, std::vector<long long>(16));
    for (int i = 0; i < 64; ++i) dp[i][0] = 1;
    for (int length = 3; length < n; ++length) {
        std::vector<std::vector<long long>> next(64, std::vector<long long>(16));
        for (int code = 0; code < 256; ++code) {
            int bit = hit[code];
            for (int mask = 0; mask < 16; ++mask)
                if ((mask & bit) == 0)
                    next[code%64][mask | bit] += dp[code/4][mask];
        }
        dp.swap(next);
    }
    long long ans = 0;
    for (int i = 0; i < 64; ++i) ans += dp[i][15];
    return ans;
}

int main() {
    std::cout << solve(30) << '\n';
}
