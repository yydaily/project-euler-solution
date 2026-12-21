#include <iostream>
#include <vector>

constexpr int MOD = 1020340567;

int solve(int n) {
    std::vector<int> sums(n+1);
    int power = 1;
    for (int i = 1; i <= n; ++i) {
        sums[i] = i == 1 ? 2 : power;
        power = 2*power % MOD;
    }

    int total = 0;
    for (int d = 1; d <= n; ++d) {
        total = (total+sums[d]) % MOD;
        for (int j = 2*d; j <= n; j += d) {
            sums[j] -= sums[d];
            if (sums[j] < 0) sums[j] += MOD;
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
