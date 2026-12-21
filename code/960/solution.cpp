#include <iostream>

using I = long long;
const I MOD = 1000000007;

I power(int base, int exponent) {
    I value = 1;
    for (int i = 0; i < exponent; ++i)
        value = value * base % MOD;
    return value;
}

I solve(int n) {
    I choose[101] = {1};
    for (int i = 1; i <= n; ++i)
        for (int j = i; j >= 1; --j)
            choose[j] = (choose[j]+choose[j-1]) % MOD;

    I sum = 0;
    for (int k = 1; k <= n/2; ++k) {
        I edges = choose[k] * power(k, k-1) % MOD;
        edges = edges * power(n-k, n-k-1) % MOD;
        if (2*k == n) edges = edges * 500000004 % MOD;
        sum = (sum + k*edges) % MOD;
    }
    for (int i = 2; i < n; ++i) sum = sum*i % MOD;
    return sum;
}

int main() {
    std::cout << solve(100) << '\n';
}
