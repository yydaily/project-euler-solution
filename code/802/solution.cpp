#include <iostream>
#include <vector>
#include <cmath>

constexpr int MOD = 1020340567;

int solve(int n) {
    int r = (int)std::sqrt(n), size = r + n/(r+1);
    std::vector<int> sums(size+1);
    // Visit the distinct floor quotients of n in increasing order.
    for (int i = 1; i <= size; ++i) {
        int t = i <= r ? i : n/(size+1-i);
        long long total = 1, base = 2;
        for (int e = t; e > 0; e /= 2) {
            if (e%2 == 1) total = total*base % MOD;
            base = base*base % MOD;
        }
        for (int left = 2; left <= t; ) {
            int q = t/left, right = t/q;
            int index = q <= r ? q : size+1-n/q;
            total -= (long long)(right-left+1)*sums[index];
            left = right+1;
        }
        sums[i] = (int)((total % MOD + MOD) % MOD);
    }
    return sums[size];
}

int main() {
    std::cout << solve(10000000) << '\n';
}
