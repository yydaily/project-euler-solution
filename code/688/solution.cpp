#include <iostream>
#include <vector>

long long solve(long long n) {
    const long long mod = 1000000007;
    long long ans = 0;
    for (long long k = 1; k*(k+1)/2 <= n; ++k) {
        long long count = n-k*(k+1)/2+1;
        long long q = count/k % mod, r = count%k;
        long long triangle = q*(q+1)/2 % mod;
        ans = (ans+k*triangle+r*(q+1)) % mod;
    }
    return ans;
}

int main() {
    std::cout << solve(10000000000000000LL) << '\n';
}
