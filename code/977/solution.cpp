#include <iostream>

using I = long long;
const I MOD = 1000000007;

I power(I a, I b) {
    I v = 1;
    while (b > 0) {
        if (b%2 == 1) v = v*a % MOD;
        a = a*a % MOD;
        b /= 2;
    }
    return v;
}

I solve(int n) {
    I total = 0;
    for (int d = 1; d <= n; ++d) {
        I q = (n-1)/d, r = (n-1)%d;
        I a = power(q,d-1-r)*power(q+1,r+1) % MOD;
        total = (total + (1+q*q)%MOD*a) % MOD;
    }
    // Sum j^(d+1) over d*j < n in the other order.
    total = (total + MOD - 2*(n-1)) % MOD;
    for (I j = 2; j < n; ++j) {
        I limit = (n-1)/j;
        I series = (power(j,limit)+MOD-1)*power(j-1,MOD-2) % MOD;
        I term = 2*j*j%MOD * series % MOD;
        total = (total+MOD-term) % MOD;
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
