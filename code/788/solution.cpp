#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int n) {
    const long long mod = 1000000007;
    std::vector<long long> inv(n/2+1);
    long long count = 0, total = 0, tie = 1;
    for (int len = 1; len <= n; ++len) {
        if (len % 2 == 1) {
            count = (10*count + tie) % mod;
        } else {
            int m = len/2;
            inv[m] = m == 1 ? 1 : mod - mod/m*inv[(int)(mod%m)] % mod;
            long long half = tie * (9*(2*m-1)) % mod * inv[m] % mod;
            tie = 2*half % mod;
            count = (10*count + mod - half) % mod;
        }
        total = (total + 9*count) % mod;
    }
    return total;
}

int main() {
    std::cout << solve(2022) << '\n';
}
