#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long prefix(long long k) {
    long long power = 1, base = 10, r = k%9;
    for (long long q = k/9; q > 0; q /= 2) {
        if (q%2 == 1) power = power*base % MOD;
        base = base*base % MOD;
    }
    return ((6+r*(r+3)/2)*power - k%MOD - 6 + 2*MOD) % MOD;
}

long long solve() {
    long long a = 0, b = 1, ans = 0;
    for (int i = 2; i <= 90; ++i) {
        long long next = a+b;
        a = b;
        b = next;
        ans += prefix(b);
    }
    return ans % MOD;
}

int main() {
    std::cout << solve() << '\n';
}
