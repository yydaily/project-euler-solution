#include <iostream>
#include <vector>
long long solve(int n) {
    const long long mod = 987654319;
    std::vector<long long> expected(n+1);
    expected[0] = 1;
    for (int k = 1; k <= n; ++k) {
        long long sum = 0;
        for (int left = 0; left < k; ++left)
            sum = (sum+expected[left]*expected[k-1-left])%mod;
        expected[k] = (2*k-1)*sum%mod;
    }
    return expected[n];
}

int main() {
    std::cout << solve(100) << '\n';
}
