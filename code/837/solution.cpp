#include <iostream>

using Int = long long;
constexpr Int mod = 1234567891;

Int inverse(Int x) {
    Int y = 1;
    for (Int e = mod-2; e; e /= 2) {
        if (e%2) y = y*x%mod;
        x = x*x%mod;
    }
    return y;
}

Int solve(Int m, Int n) {
    if ((m+n)%2) return 0;
    if (m > n) return solve(n,m);
    Int half = (m+n)/2;
    Int prev = 0, curr = 1, falling = 1, factorial = 1;
    for (Int k = 0; k < m; ++k) {
        // curr = k! [x^k] (1-x+x^2)^half.
        Int next = ((k-half)*curr + k*(2*half-k+1)%mod*prev)%mod;
        prev = curr;
        curr = (next+mod)%mod;
        falling = falling*(2*half-k)%mod;
        factorial = factorial*(k+1)%mod;
    }
    return (falling+2*curr)%mod*inverse(3*factorial%mod)%mod;
}

int main() {
    std::cout << solve(123456789, 987654321) << '\n';
}
