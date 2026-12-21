#include <iostream>
#include <map>
using I = long long;
const I MOD = 1234567891;
std::map<I, I> memo = {{0, 0}, {1, 1}, {2, 1}, {3, 1}, {4, 2}};

I cube(I x) {
    return x*x % MOD * x % MOD;
}

I solve(I n) {
    if (memo.count(n)) return memo[n];
    I k = n / 2;
    I a = solve(k-2), b = solve(k-1), c = solve(k);
    I d = solve(k+1), e = solve(k+2);
    I value;
    if (n % 2 == 1) {
        I left = e * cube(c) % MOD, right = b * cube(d) % MOD;
        value = k % 2 == 1 ? left - 2*right : right - 2*left;
    } else {
        I diff = e*b % MOD * b % MOD - a*d % MOD * d % MOD;
        value = c * diff;
        if (k % 2 == 1) value = -value;
    }
    memo[n] = (value % MOD + MOD) % MOD;
    return memo[n];
}

int main() {
    std::cout << solve(1000000000000000003) << '\n';
}
