#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long triangle(long long x) {
    if (x <= 0) return 0;
    x %= MOD;
    return x * (x+1) % MOD * ((MOD+1)/2) % MOD;
}

long long solve(long long n) {
    long long pairs = triangle(n+1), result = 0;
    for (long long bit = 1; bit <= n; bit *= 2) {
        long long q = n/(2*bit), r = n%(2*bit), d = bit % MOD;
        long long partial = (triangle(r+1) + 2*MOD - 2*triangle(r+1-bit)) % MOD;
        long long full = triangle(q) * d % MOD * d % MOD;
        long long zero = (full + (q+1) % MOD * partial) % MOD;
        result = (result + 2*d*((pairs + MOD - zero) % MOD)) % MOD;
    }
    return result;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
