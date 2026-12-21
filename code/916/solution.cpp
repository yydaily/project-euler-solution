#include <iostream>

using Int = long long;
constexpr Int mod = 1000000007;

Int inverse(Int x) {
    Int result = 1;
    for (Int e = mod-2; e > 0; e /= 2) {
        if (e % 2 == 1) result = result*x % mod;
        x = x*x % mod;
    }
    return result;
}

Int solve(Int n) {
    Int top = 1, bottom = 1;
    for (Int i = 1; i <= n; ++i) {
        top = top*(n+i) % mod;
        bottom = bottom*i % mod;
    }
    Int equal = top*inverse(bottom*(n+1) % mod) % mod;
    Int skew = equal*(3*n) % mod * inverse(n+2) % mod;
    return (equal*equal + skew*skew) % mod;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
