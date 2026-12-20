#include <iostream>
#include <vector>
#include <algorithm>

const int MOD = 123123123;

bool valid(int n) {
    if (n == 1) return true;
    int freq[3]{};
    for (; n > 0; n /= 10) {
        int d = n%10;
        if (d < 1 || d > 3) return false;
        ++freq[d-1];
    }
    for (int f : freq)
        if (f > 0 && !valid(f)) return false;
    return true;
}

long long solve(long long rank) {
    for (int length = 1; ; ++length) {
        int w = length+1;
        std::vector<bool> allowed(w);
        for (int i = 0; i <= length; ++i) allowed[i] = valid(i);
        std::vector<long long> dp(w*w*w);
        for (int a = length; a >= 0; --a)
            for (int b = length-a; b >= 0; --b)
                for (int c = length-a-b; c >= 0; --c) {
                    int i = (a*w+b)*w+c;
                    if (a+b+c == length)
                        dp[i] = allowed[a] && allowed[b] && allowed[c] ? 1 : 0;
                    else
                        dp[i] = std::min(rank, dp[i+w*w]+dp[i+w]+dp[i+1]);
                }
        if (rank > dp[0]) {
            rank -= dp[0];
            continue;
        }
        int step[] = {w*w, w, 1};
        int prefix = 0;
        long long ans = 0;
        for (int i = 0; i < length; ++i) {
            for (int d = 0; d < 3; ++d) {
                long long size = dp[prefix+step[d]];
                if (rank <= size) {
                    prefix += step[d];
                    ans = (10*ans+d+1)%MOD;
                    break;
                }
                rank -= size;
            }
        }
        return ans;
    }
}

int main() {
    std::cout << solve(111111111111222333LL) << '\n';
}
