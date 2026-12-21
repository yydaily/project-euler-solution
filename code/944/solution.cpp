#include <iostream>

const long long mod = 1234567891;
long long table[3][65536];

long long pow2(long long e) {
    long long v = table[0][e & 65535] * table[1][(e >> 16) & 65535] % mod;
    return v * table[2][e >> 32] % mod;
}

long long solve(long long n) {
    long long step = 2;
    for (int i = 0; i < 3; ++i) {
        long long v = 1;
        for (int j = 0; j < 65536; ++j) {
            table[i][j] = v;
            v = v*step % mod;
        }
        step = v;
    }

    long long ans = 0, before = pow2(n-1);
    for (long long left = 2; left <= n; ) {
        long long q = n/left, right = n/q;
        long long after = pow2(n-right);
        long long x = q % mod;
        long long triangle = x*(x+1)/2 % mod;
        ans = (ans + (before-after)*triangle) % mod;
        before = after;
        left = right+1;
    }
    return (ans+mod) % mod;
}

int main() {
    std::cout << solve(100000000000000) << '\n';
}
